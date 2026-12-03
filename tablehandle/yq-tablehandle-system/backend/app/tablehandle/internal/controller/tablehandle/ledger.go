package tablehandle

import (
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/glog"
	"github.com/xuri/excelize/v2"
	"multi-system/yq-tablehandle-system/backend/app/tablehandle/internal/logic/ledger"
)

var archiveID = regexp.MustCompile(`^[a-zA-Z0-9_-]{1,96}$`)
var badLedger = errors.New("请求参数或工作簿无效")

type ledgerAction func(*ghttp.Request, string) (any, error)

func ledgerHandler(action ledgerAction) ghttp.HandlerFunc {
	return func(req *ghttp.Request) {
		id := req.GetRouter("id").String()
		if id != "" && !archiveID.MatchString(id) {
			writeJSON(req, 400, map[string]string{"error": "编号无效"})
			return
		}
		value, err := action(req, id)
		if err == nil {
			writeJSON(req, 200, value)
			return
		}
		var invalid apiError
		status, msg := 500, "台账服务不可用，请重试"
		switch {
		case errors.As(err, &invalid):
			status, msg = invalid.status, invalid.message
		case errors.Is(err, ledger.InvalidClassification):
			status, msg = 400, err.Error()
		case errors.Is(err, badLedger):
			status, msg = 400, err.Error()
		case errors.Is(err, ledger.Conflict):
			status, msg = 409, err.Error()
		case errors.Is(err, sql.ErrNoRows):
			status, msg = 404, "记录不存在"
		default:
			glog.Errorf(req.Context(), "report ledger: %v", err)
		}
		writeJSON(req, status, map[string]string{"error": msg})
	}
}
func BindLedger(server *ghttp.Server, db *sql.DB) {
	group := server.Group("/api")
	store := ledger.Store{DB: db}
	access := loadAutomationAccess()
	bindAutomationSchedules(group, store, access)
	bindAutomationResults(group, store, access)
	bindAutomationReviews(group, store, access)
	bindAutomationJobs(group, store, access)
	bindClassifications(group, store)
	for _, route := range []string{"/report-templates", "/report-runs"} {
		runs := route == "/report-runs"
		group.GET(route, ledgerHandler(func(req *ghttp.Request, _ string) (any, error) {
			query := req.URL.Query()
			page, size := 1, 20
			var err error
			if query.Has("page") {
				page, err = strconv.Atoi(query.Get("page"))
				if err != nil || page < 1 || page > 10000000 {
					return nil, badLedger
				}
			}
			if query.Has("pageSize") {
				size, err = strconv.Atoi(query.Get("pageSize"))
				if err != nil || (size != 20 && size != 50 && size != 100) {
					return nil, badLedger
				}
			}
			for _, key := range []string{"start", "end"} {
				if query.Has(key) {
					if _, err = time.Parse(time.RFC3339, query.Get(key)); err != nil {
						return nil, badLedger
					}
				}
			}
			status := query.Get("filterStatus")
			if status != "" && (runs || (status != "fixed" && status != "pending" && status != "unconfigured")) {
				return nil, badLedger
			}
			return store.List(req.Context(), runs, ledger.Query{FilterStatus: status, Parent: query.Get("parent"), Factory: query.Get("factory"), Line: query.Get("line"), Rule: query.Get("rule"), Name: query.Get("name"), Source: query.Get("source"), Creator: query.Get("creator"), Template: query.Get("template"), Start: query.Get("start"), End: query.Get("end"), Page: page, Size: size})
		}))
	}
	group.GET("/report-templates/:id", ledgerHandler(func(req *ghttp.Request, id string) (any, error) { return store.Template(req.Context(), id) }))
	group.GET("/report-templates/:id/original", ledgerHandler(func(req *ghttp.Request, id string) (any, error) {
		version := 0
		if requested := req.URL.Query().Get("version"); requested != "" {
			var err error
			version, err = strconv.Atoi(requested)
			if err != nil || version < 1 {
				return nil, badLedger
			}
		}
		data, err := store.OriginalVersion(req.Context(), id, version)
		return map[string]any{"bytes": data}, err
	}))
	save := ledgerHandler(func(req *ghttp.Request, id string) (any, error) {
		var item ledger.Template
		var data []byte
		create := id == ""
		if create {
			if err := req.Request.ParseMultipartForm(9 << 20); err != nil {
				return nil, badLedger
			}
			defer req.Request.MultipartForm.RemoveAll()
			if err := json.Unmarshal([]byte(req.Request.FormValue("metadata")), &item); err != nil {
				return nil, badLedger
			}
			file, header, err := req.Request.FormFile("file")
			if err != nil {
				return nil, badLedger
			}
			defer file.Close()
			if header.Size > 8<<20 {
				return nil, badLedger
			}
			book, err := excelize.OpenReader(file, openOptions)
			if err != nil {
				return nil, badLedger
			}
			book.Close()
			if _, err = file.Seek(0, 0); err != nil {
				return nil, err
			}
			data, err = io.ReadAll(file)
			if err != nil {
				return nil, err
			}
		} else {
			if json.NewDecoder(req.Body).Decode(&item) != nil || item.Version < 1 {
				return nil, badLedger
			}
			item.ID = id
		}
		item.Name = strings.TrimSpace(item.Name)
		item.Source = inspectionTable
		if !archiveID.MatchString(item.ID) || item.Name == "" || len(item.Name) > 512 || !ledger.ValidObject(item.Config) || create && item.Filename == "" {
			return nil, badLedger
		}
		version, err := store.Save(req.Context(), item, data, "未识别", create)
		return map[string]int{"version": version}, err
	})
	group.POST("/report-templates", save)
	group.PUT("/report-templates/:id", save)
	group.POST("/report-runs", ledgerHandler(func(req *ghttp.Request, _ string) (any, error) {
		var item ledger.Run
		if json.NewDecoder(req.Body).Decode(&item) != nil || !archiveID.MatchString(item.ID) || !archiveID.MatchString(item.TemplateID) || item.Version < 1 || item.Filled < 0 || item.Take != nil && *item.Take < 0 || item.Name == "" || !ledger.ValidObject(item.Filters) {
			return nil, badLedger
		}
		return map[string]string{"id": item.ID}, store.Adopt(req.Context(), item)
	}))
	group.GET("/report-runs/:id", ledgerHandler(func(req *ghttp.Request, id string) (any, error) { return store.Run(req.Context(), id) }))
	group.PUT("/report-runs/:id/workbook", ledgerHandler(func(req *ghttp.Request, id string) (any, error) {
		var input struct{ Snapshot json.RawMessage }
		if json.NewDecoder(req.Body).Decode(&input) != nil || !ledger.ValidObject(input.Snapshot) {
			return nil, badLedger
		}
		return map[string]bool{"saved": true}, store.SaveSnapshot(req.Context(), id, input.Snapshot)
	}))
	group.GET("/report-runs/:id/workbook", ledgerHandler(func(req *ghttp.Request, id string) (any, error) { return store.Snapshot(req.Context(), id) }))
}
