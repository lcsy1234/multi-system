package tablehandle

import (
	"bytes"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/xuri/excelize/v2"
	"multi-system/yq-tablehandle-system/backend/app/tablehandle/internal/consts"
	"multi-system/yq-tablehandle-system/backend/app/tablehandle/internal/logic/ledger"
)

type reviewCellEdit struct {
	Sheet   string `json:"sheet"`
	Address string `json:"address"`
	Value   any    `json:"value"`
}

type automationReviewInput struct {
	Revision int              `json:"revision"`
	Version  int              `json:"version"`
	Reason   string           `json:"reason"`
	Edits    []reviewCellEdit `json:"edits"`
}

func bindAutomationReviews(group *ghttp.RouterGroup, store ledger.Store, access *automationAccess) {
	const path = "/automation/results/:id/:group/review"
	group.GET(path, automationHandler(access, false, func(req *ghttp.Request, actor automationPrincipal) (any, error) {
		item, err := authorizedResult(req, store, actor)
		if err != nil {
			return nil, err
		}
		var revision int
		if raw := req.URL.Query().Get("revision"); raw != "" {
			revision, err = strconv.Atoi(raw)
			if err != nil || revision < 1 {
				return nil, apiError{400, "核对版本无效"}
			}
		}
		return store.AutomationReview(req.Context(), actor.Factories, item.JobID, item.GroupKey, revision)
	}))
	group.PUT(path, automationReviewAction(access, store, "save"))
	group.POST(path+"/confirm", automationReviewAction(access, store, "confirm"))
	group.POST(path+"/amend", automationReviewAction(access, store, "amend"))
}

func automationReviewAction(access *automationAccess, store ledger.Store, action string) ghttp.HandlerFunc {
	return automationHandler(access, false, func(req *ghttp.Request, actor automationPrincipal) (any, error) {
		item, err := authorizedResult(req, store, actor)
		if err != nil {
			return nil, err
		}
		input, err := readReviewInput(req)
		if err != nil {
			return nil, err
		}
		change := ledger.AutomationReviewChange{Revision: input.Revision, Version: input.Version}
		switch action {
		case "save":
			change.Workbook, err = editedAutomationWorkbook(req, store, actor, item, input)
		case "confirm":
			change.Confirm = true
		case "amend":
			change.Amendment = strings.TrimSpace(input.Reason)
			if change.Amendment == "" {
				return nil, apiError{400, "请填写订正原因"}
			}
		}
		if err != nil {
			return nil, err
		}
		review, err := store.ChangeAutomationReview(req.Context(), actor.Factories, item.JobID, item.GroupKey, actor.Name, change)
		review.Workbook = nil
		return review, err
	})
}

func readReviewInput(req *ghttp.Request) (automationReviewInput, error) {
	var input automationReviewInput
	decoder := json.NewDecoder(http.MaxBytesReader(req.Response.RawWriter(), req.Body, 512<<10))
	decoder.UseNumber()
	if err := decoder.Decode(&input); err != nil || input.Revision < 1 || input.Version < 0 || len(input.Reason) > 1024 {
		return input, apiError{400, "核对请求的版本或说明无效"}
	}
	return input, nil
}

func editedAutomationWorkbook(req *ghttp.Request, store ledger.Store, actor automationPrincipal, item ledger.AutomationResult, input automationReviewInput) ([]byte, error) {
	if len(input.Edits) == 0 || len(input.Edits) > 2000 {
		return nil, apiError{400, "请提交一至两千个单元格改值"}
	}
	review, err := store.AutomationReview(req.Context(), actor.Factories, item.JobID, item.GroupKey, 0)
	if err != nil {
		return nil, err
	}
	if review.Revision != input.Revision || review.Version != input.Version || review.State != consts.ReportItemReview {
		return nil, ledger.Conflict
	}
	return applyReviewWorkbookEdits(review.Workbook, input.Edits)
}

func applyReviewWorkbookEdits(original []byte, edits []reviewCellEdit) ([]byte, error) {
	book, err := excelize.OpenReader(bytes.NewReader(original), openOptions)
	if err != nil {
		return nil, apiError{422, "基准工作簿无法读取"}
	}
	defer book.Close()
	seen := map[[2]string]bool{}
	merges := map[string][]excelize.MergeCell{}
	for _, edit := range edits {
		column, row, err := excelize.CellNameToCoordinates(edit.Address)
		if err != nil || row > 12000 || column > 12000 {
			return nil, apiError{400, "单元格坐标超出填报范围"}
		}
		address, err := excelize.CoordinatesToCellName(column, row)
		if err != nil {
			return nil, apiError{400, "单元格坐标无效"}
		}
		key := [2]string{edit.Sheet, address}
		if seen[key] {
			return nil, apiError{400, "单元格改值重复"}
		}
		seen[key] = true
		ranges, cached := merges[edit.Sheet]
		if !cached {
			ranges, err = book.GetMergeCells(edit.Sheet)
			if err != nil {
				return nil, apiError{400, "工作表不存在"}
			}
			merges[edit.Sheet] = ranges
		}
		for _, merge := range ranges {
			left, top, _ := excelize.CellNameToCoordinates(merge.GetStartAxis())
			right, bottom, _ := excelize.CellNameToCoordinates(merge.GetEndAxis())
			if column >= left && column <= right && row >= top && row <= bottom && address != merge.GetStartAxis() {
				return nil, apiError{400, "请填写合并区域的左上单元格"}
			}
		}
		if err := setReviewCell(book, edit.Sheet, address, edit.Value); err != nil {
			return nil, err
		}
	}
	buffer, err := book.WriteToBuffer()
	if err != nil {
		return nil, err
	}
	return buffer.Bytes(), nil
}

func setReviewCell(book *excelize.File, sheet, address string, value any) error {
	formula, err := book.GetCellFormula(sheet, address)
	if err != nil || formula != "" {
		return apiError{400, "公式单元格应在模板中维护"}
	}
	switch value := value.(type) {
	case string:
		return book.SetCellStr(sheet, address, value)
	case bool, nil:
		return book.SetCellValue(sheet, address, value)
	case json.Number:
		number, err := value.Float64()
		if err == nil {
			return book.SetCellValue(sheet, address, number)
		}
	}
	return apiError{400, "工作簿补填只接受文本、数值、布尔值或清空"}
}
