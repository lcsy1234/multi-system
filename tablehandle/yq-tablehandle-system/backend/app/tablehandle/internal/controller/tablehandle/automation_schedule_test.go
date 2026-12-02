package tablehandle

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/xuri/excelize/v2"
	"multi-system/yq-tablehandle-system/backend/app/tablehandle/internal/logic/ledger"
	"multi-system/yq-tablehandle-system/backend/utility/idgen"
)

func TestAutomationScheduleAPIEnforcesFactoryScope(t *testing.T) {
	ctx := context.Background()
	token := strings.Repeat("m", 32)
	reviewer := strings.Repeat("r", 32)
	allToken := strings.Repeat("a", 32)
	t.Setenv("TABLEHANDLE_AUTOMATION_ACCESS", `[{"name":"配置人","manage":true,"factories":["A"],"token":"`+token+`"},{"name":"核对人","factories":["A"],"token":"`+reviewer+`"},{"name":"全厂配置人","manage":true,"factories":["A","B","C"],"token":"`+allToken+`"}]`)
	path := filepath.Join(t.TempDir(), "source.sqlite")
	t.Setenv("TABLEHANDLE_INSPECTION_DB", path)
	source, err := sql.Open("sqlite3", path)
	if err != nil {
		t.Fatal(err)
	}
	defer source.Close()
	_, err = source.Exec(`CREATE TABLE fields(key TEXT,label TEXT);
		INSERT INTO fields VALUES ('task_code','任务'),('factory_code','工厂'),('first_exec_time','执行时间'),('line_code','产线'),('sku_codes','SKU');
		CREATE TABLE ads_inspection_task_detail(task_code TEXT,factory_code TEXT,first_exec_time TEXT,line_code TEXT,sku_codes TEXT)`)
	if err != nil {
		t.Fatal(err)
	}
	local := time.Now().In(time.FixedZone("CST", 8*60*60))
	for _, factory := range []string{"A", "B"} {
		if _, err := source.Exec("INSERT INTO ads_inspection_task_detail VALUES(?,?,?,?,?)", factory, factory, local.Add(-20*time.Minute).Format(inspectionLocalTime), "LINE-"+factory, "SKU-001, SKU-002"); err != nil {
			t.Fatal(err)
		}
	}
	db, err := ledger.OpenLocal(filepath.Join(t.TempDir(), "ledger.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	book := excelize.NewFile()
	defer book.Close()
	if err := book.SetCellStr("Sheet1", "A2", "工厂"); err != nil {
		t.Fatal(err)
	}
	original, err := book.WriteToBuffer()
	if err != nil {
		t.Fatal(err)
	}
	store := ledger.Store{DB: db}
	if _, err := store.Save(ctx, ledger.Template{ID: "fixture", Filename: "fixture.xlsx", Name: "巡检", Config: json.RawMessage("{}")}, original.Bytes(), "配置人", true); err != nil {
		t.Fatal(err)
	}
	server := ghttp.GetServer(idgen.Hex128())
	server.SetAddr("127.0.0.1:0")
	server.SetDumpRouterMap(false)
	BindLedger(server, db)
	if err := server.Start(); err != nil {
		t.Fatal(err)
	}
	defer server.Shutdown()
	call := func(method, path, body string, cookie *http.Cookie, status int) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		if cookie != nil {
			req.AddCookie(cookie)
		}
		res := httptest.NewRecorder()
		server.ServeHTTP(res, req)
		if res.Code != status {
			t.Fatalf("%s %s = %d %s; want %d", method, path, res.Code, res.Body.String(), status)
		}
		return res
	}
	cookie := call("POST", "/api/automation/session", `{"token":"`+token+`"}`, nil, 200).Result().Cookies()[0]
	reviewCookie := call("POST", "/api/automation/session", `{"token":"`+reviewer+`"}`, nil, 200).Result().Cookies()[0]
	body := `{"templateCode":"fixture","templateVersion":1,"dailyTime":"` + local.Add(2*time.Minute).Format("15:04") + `","windowHours":2,"enabled":true,
		"rules":{"factoryField":"task_code","timeField":"first_exec_time","factories":["A"],"splitFields":["factory_code"],
		"sheets":[{"name":"Sheet1","width":3,"height":2,"rule":{"mode":"record","start":"A1","end":"C2","header":"task_code","lines":{"2":"factory_code"}}}]}}`
	call("POST", "/api/automation/preview", body, nil, 401)
	call("POST", "/api/automation/preview", body, reviewCookie, 403)
	call("POST", "/api/automation/preview", strings.Replace(body, `["A"]`, `["B"]`, 1), cookie, 403)
	emptyWindow := strings.Replace(body, local.Add(2*time.Minute).Format("15:04"), local.Add(3*time.Hour).Format("15:04"), 1)
	call("POST", "/api/automation/preview", strings.Replace(emptyWindow, `"height":2`, `"height":1`, 1), cookie, 400)
	preview := call("POST", "/api/automation/preview", body, cookie, 200)
	var payload struct {
		Matched int
		Sample  []byte
	}
	if err := json.Unmarshal(preview.Body.Bytes(), &payload); err != nil || payload.Matched != 1 || len(payload.Sample) == 0 {
		t.Fatalf("preview missing authorized sample: %+v, %v", payload, err)
	}
	call("PUT", "/api/automation/schedules/fixture", body, cookie, 200)
	call("PUT", "/api/automation/schedules/fixture", body, cookie, 409)
	call("GET", "/api/automation/schedules/fixture", "", cookie, 200)
	call("PUT", "/api/automation/schedules/fixture", `{"scheduleVersion":1,"enabled":false}`, cookie, 200)

	var config automationScheduleInput
	if err := json.Unmarshal([]byte(body), &config); err != nil {
		t.Fatal(err)
	}
	config.Rules.FactoryField = automationFactoryField
	config.Rules.Factories = []string{"A", "B", "C"}
	rules, err := json.Marshal(config.Rules)
	if err != nil {
		t.Fatal(err)
	}
	planned := local.Truncate(time.Minute)
	if _, err := store.PublishSchedule(ctx, ledger.SchedulePublication{
		TemplateCode: "fixture", TemplateVersion: 1, ScheduleVersion: 2, NextAt: planned, WindowHours: 2, Rules: rules,
	}); err != nil {
		t.Fatal(err)
	}
	now := func() time.Time { return planned }
	job, err := captureNextInspection(ctx, store, inspectionSource{db: source}, now)
	if err != nil || job == nil {
		t.Fatalf("capture = %+v, %v", job, err)
	}
	if _, err := renderNextInspection(ctx, store, now); err != nil {
		t.Fatal(err)
	}
	call("GET", "/api/automation/results", "", nil, 401)
	call("GET", "/api/report-runs/"+job.ID+"/workbook", "", reviewCookie, 404)
	checkAutomationResultAccess(t, func(path string, status int) *httptest.ResponseRecorder {
		return call("GET", path, "", reviewCookie, status)
	}, job.ID)
	foreign, err := inspectionGroupKey([]string{"B"})
	if err != nil {
		t.Fatal(err)
	}
	foreignReview := "/api/automation/results/" + job.ID + "/" + foreign + "/review"
	call("GET", foreignReview, "", reviewCookie, 404)
	call("PUT", foreignReview, `{"revision":1,"version":0,"edits":[{"sheet":"Sheet1","address":"B2","value":"禁止"}]}`, reviewCookie, 404)
	call("POST", foreignReview+"/confirm", `{"revision":1,"version":0}`, reviewCookie, 404)
	call("POST", foreignReview+"/amend", `{"revision":1,"version":0,"reason":"禁止"}`, reviewCookie, 404)
	all := call("POST", "/api/automation/session", `{"token":"`+allToken+`"}`, nil, 200).Result().Cookies()[0]
	endpoint := "/api/automation/jobs/" + job.ID + "/recalculate"
	request := `{"requestKey":"late-fixture"}`
	call("POST", endpoint, request, cookie, 403)
	updated, err := source.Exec("UPDATE ads_inspection_task_detail SET task_code='A-LATE' WHERE factory_code='A'")
	if err != nil {
		t.Fatal(err)
	}
	if changed, err := updated.RowsAffected(); err != nil || changed != 1 {
		t.Fatalf("late record update = %d, %v", changed, err)
	}
	if _, err := source.Exec("UPDATE ads_inspection_task_detail SET factory_code='C' WHERE factory_code='B'"); err != nil {
		t.Fatal(err)
	}
	var child ledger.AutomationJob
	first := call("POST", endpoint, request, all, 200)
	second := call("POST", endpoint, request, all, 200)
	if err := json.Unmarshal(first.Body.Bytes(), &child); err != nil || child.ParentID != job.ID || first.Body.String() != second.Body.String() {
		t.Fatalf("recalculation job = %s / %s, %v", first.Body, second.Body, err)
	}
	if next, err := captureNextInspection(ctx, store, inspectionSource{db: source}, now); err != nil || next == nil || next.ID != child.ID {
		t.Fatalf("late capture = %+v, %v", next, err)
	}
	if _, err := renderNextInspection(ctx, store, now); err != nil {
		t.Fatal(err)
	}
	comparePath := "/api/automation/jobs/" + child.ID + "/compare"
	call("GET", comparePath, "", cookie, 403)
	groups := call("GET", comparePath, "", all, 200)
	if !strings.Contains(groups.Body.String(), `"total":3`) {
		t.Fatalf("comparison groups = %s", groups.Body)
	}
	for factory, want := range map[string]string{"A": "changed", "B": "removed", "C": "added"} {
		key, err := inspectionGroupKey([]string{factory})
		if err != nil {
			t.Fatal(err)
		}
		result := call("GET", comparePath+"/"+key, "", all, 200)
		var comparison automationComparison
		if err := json.Unmarshal(result.Body.Bytes(), &comparison); err != nil || comparison.Kind != want {
			t.Fatalf("factory %s comparison = %s, %v", factory, result.Body, err)
		}
		if factory == "A" && (comparison.Total != 1 || comparison.Cells[0].Address != "B1" || comparison.Cells[0].After != "A-LATE") {
			t.Fatalf("cell differences = %+v", comparison)
		}
	}
}

func checkAutomationResultAccess(t *testing.T, get func(string, int) *httptest.ResponseRecorder, jobID string) {
	t.Helper()
	const results = "/api/automation/results"
	response := get(results, 200)
	var page ledger.AutomationResultsPage
	if err := json.Unmarshal(response.Body.Bytes(), &page); err != nil || page.Total != 1 || len(page.Items) != 1 || page.Items[0].Factory != "A" {
		t.Fatalf("scoped list = %s (%v)", response.Body, err)
	}
	get(results+"?factory=B", 403)
	for _, test := range []struct {
		query string
		total int
	}{
		{"?line=LINE-A&product=SKU-002&rule=%E5%B7%A1%E6%A3%80", 1},
		{"?line=LINE-B&product=SKU-002", 0},
		{"?line=LINE-A&product=SKU", 0},
		{"?rule=%25", 0},
		{"?date=2020-01-01", 0},
	} {
		result := get(results+test.query, 200)
		var filtered ledger.AutomationResultsPage
		if err := json.Unmarshal(result.Body.Bytes(), &filtered); err != nil || filtered.Total != test.total {
			t.Fatalf("filters %s: %s (%v)", test.query, result.Body, err)
		}
	}
	for _, factory := range []string{"A", "B"} {
		key, err := inspectionGroupKey([]string{factory})
		if err != nil {
			t.Fatal(err)
		}
		path := results + "/" + jobID + "/" + key
		status := 200
		if factory == "B" {
			status = 404
		}
		get(path, status)
		get(path+"/workbook", status)
		rows := get(path+"/rows", status)
		if factory == "A" && (!strings.Contains(rows.Body.String(), `"total":1`) || strings.Contains(rows.Body.String(), `"factory_code":"B"`)) {
			t.Fatalf("unscoped source rows: %s", rows.Body)
		}
	}
}
