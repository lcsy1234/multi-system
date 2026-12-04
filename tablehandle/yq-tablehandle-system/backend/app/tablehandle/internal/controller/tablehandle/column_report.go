package tablehandle

import (
	"context"
	"io"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/glog"
	"github.com/xuri/excelize/v2"
	"multi-system/yq-tablehandle-system/backend/app/tablehandle/internal/logic/report"
)

type columnReportRequest struct {
	Query         *inspectionQuery    `json:"query,omitempty"`
	Take          int                 `json:"take,omitempty"`
	ExpectedCount int                 `json:"expectedCount,omitempty"`
	ID            string              `json:"id"`
	Sheets        []columnReportSheet `json:"sheets"`
	Fields        []string            `json:"fields"`
	Records       []map[string]string `json:"records"`
}

type columnReportSheet struct {
	ColumnWidths map[int]int              `json:"columnWidths,omitempty"`
	Name         string                   `json:"name"`
	Rule         report.ColumnRule        `json:"rule"`
	Detail       *report.DetailRule       `json:"detail,omitempty"`
	Computed     map[string]string        `json:"computed,omitempty"`
	Scalars      map[string]report.Scalar `json:"scalars,omitempty"`
	Conditions   []report.ReportCondition `json:"conditions,omitempty"`
	Width        int                      `json:"width"`
	Height       int                      `json:"height"`
}

type columnReportResponse struct {
	Workbook []byte                       `json:"workbook"`
	Plans    map[string]report.ColumnPlan `json:"plans"`
}

func bindColumnReports(group *ghttp.RouterGroup, directory string, source inspectionSource) {
	group.POST("/column-reports", jsonHandler(8<<20, "动态列表单生成参数无效", func(ctx context.Context, input *columnReportRequest) (*columnReportResponse, error) {
		glog.Info(ctx, "生成动态列表单", "templateID", input.ID)
		defer glog.Info(ctx, "结束动态列表单生成")
		if input.Query != nil {
			if err := source.snapshot(ctx, func(reader func(string) inspectionReader) error {
				return loadColumnRecords(ctx, input, reader)
			}); err != nil {
				return nil, err
			}
		}
		return generateColumnReport(directory, input)
	}))
}

func loadColumnRecords(ctx context.Context, input *columnReportRequest, source func(string) inspectionReader) error {
	glog.Info(ctx, "读取动态列来源记录")
	defer glog.Info(ctx, "结束读取动态列来源记录")
	if input.Take < 1 || input.Take > inspectionBatchCapacity {
		return apiError{400, "本次截取条数无效"}
	}
	meta, err := source("meta")(ctx, &inspectionQuery{})
	if err != nil {
		return err
	}
	fields, ok := (*meta)["fields"].([]inspectionField)
	if !ok {
		return apiError{500, "来源字段读取失败"}
	}
	return readColumnRecords(ctx, input, source("query"), fields)
}

func readColumnRecords(ctx context.Context, input *columnReportRequest, read inspectionReader, fields []inspectionField) error {
	glog.Debug(ctx, "分页读取报表来源行")
	input.Fields = nil
	for _, field := range fields {
		input.Fields = append(input.Fields, field.Key)
	}
	input.Records = nil
	query := *input.Query
	for len(input.Records) < input.Take {
		query.Offset = len(input.Records)
		query.Limit = min(100, input.Take-query.Offset)
		page, err := read(ctx, &query)
		if err != nil {
			return err
		}
		count, ok := (*page)["count"].(int)
		if !ok || count != input.ExpectedCount {
			return apiError{400, "筛选结果已变化，请重新生成"}
		}
		rows, ok := (*page)["rows"].([]map[string]any)
		if !ok || len(rows) != min(query.Limit, max(0, count-query.Offset)) {
			return apiError{400, "来源记录未读取完整"}
		}
		for _, row := range rows {
			values, ok := row["values"].([]string)
			if !ok || len(values) != len(fields) {
				return apiError{500, "来源记录字段无效"}
			}
			record := map[string]string{}
			for index, field := range fields {
				record[field.Key] = columnSourceValue(field.Key, values[index])
			}
			input.Records = append(input.Records, record)
		}
		if len(input.Records) >= count {
			break
		}
	}
	return nil
}

func columnSourceValue(key, value string) string {
	if !strings.Contains(inspectionDateFields, "|"+key+"|") || strings.Trim(value, "0123456789.") != "" {
		return value
	}
	serial, err := strconv.ParseFloat(value, 64)
	if err != nil || serial < 1 || serial > 2958465 {
		return value
	}
	date := time.Date(1899, time.December, 30, 0, 0, 0, 0, time.UTC).AddDate(0, 0, int(serial))
	date = date.Add(time.Duration(math.Round((serial-math.Floor(serial))*86400)) * time.Second)
	if key == "stat_date" {
		return date.Format("2006-01-02")
	}
	return date.Format("2006-01-02 15:04:05")
}

const inspectionDateFields = "|first_exec_time|stat_date|pkg_plan_start_time|pkg_push_time|pkg_almost_timeout_time|pkg_timeout_time|pkg_finish_time|task_created_at|task_updated_at|plan_start_time|push_time|almost_timeout_time|timeout_time|finish_time|last_finish_time|item_updated_at|abnormal_order_created_at|abnormal_order_updated_at|"

func generateColumnReport(directory string, input *columnReportRequest) (*columnReportResponse, error) {
	if !validID.MatchString(input.ID) {
		return nil, apiError{400, "模板编号无效"}
	}
	original, err := os.Open(filepath.Join(directory, "up-"+input.ID+".xlsx"))
	if err != nil {
		return nil, apiError{400, "模板不存在或无法读取，请重新上传"}
	}
	defer original.Close()
	return writeColumnReport(original, input)
}

func writeColumnReport(original io.Reader, input *columnReportRequest) (*columnReportResponse, error) {
	return writeGroupedColumnReport(original, input, nil)
}

func writeGroupedColumnReport(original io.Reader, input *columnReportRequest, group *discoveredGroup) (*columnReportResponse, error) {
	if len(input.Sheets) == 0 || len(input.Sheets) > 32 || len(input.Fields) == 0 || len(input.Fields) > 500 || (len(input.Records) == 0 && group == nil) || len(input.Records) > inspectionBatchCapacity {
		return nil, apiError{400, "模板、工作表或记录数量无效"}
	}
	book, err := excelize.OpenReader(original, openOptions)
	if err != nil {
		return nil, apiError{400, "模板不存在或无法读取，请重新上传"}
	}
	defer book.Close()
	result := &columnReportResponse{Plans: map[string]report.ColumnPlan{}}
	for _, sheet := range input.Sheets {
		if sheet.Width < 1 || sheet.Height < 1 || sheet.Width > 12000/sheet.Height {
			return nil, apiError{400, "工作表尺寸超出容量"}
		}
		if _, exists := result.Plans[sheet.Name]; exists {
			return nil, apiError{400, "工作表配置重复"}
		}
		rows, err := book.GetRows(sheet.Name)
		if err != nil {
			return nil, apiError{400, "工作表不存在或无法读取"}
		}
		if len(rows) > sheet.Height {
			return nil, apiError{400, "工作表行数与原件不符"}
		}
		for _, row := range rows {
			if len(row) > sheet.Width {
				return nil, apiError{400, "工作表列数与原件不符"}
			}
		}
		if group != nil {
			if err := bindGroupHeaders(book, &sheet, group); err != nil {
				return nil, err
			}
		}
		var plan report.ColumnPlan
		if len(input.Records) == 0 {
			err = clearEmptyGroup(book, sheet)
		} else {
			plan, err = writeReportSheet(book, sheet, input.Fields, input.Records)
		}
		if err != nil {
			return nil, apiError{400, err.Error()}
		}
		result.Plans[sheet.Name] = plan
	}
	buffer, err := book.WriteToBuffer()
	if err != nil {
		return nil, err
	}
	result.Workbook = buffer.Bytes()
	return result, nil
}

func writeReportSheet(book *excelize.File, sheet columnReportSheet, fields []string, records []map[string]string) (report.ColumnPlan, error) {
	shift := report.ConditionShift{}
	var plan report.ColumnPlan
	for column, pixels := range sheet.ColumnWidths {
		if column < 1 || column > sheet.Width || pixels < 24 || pixels > 1200 {
			return plan, apiError{400, "模板列宽超出范围"}
		}
		name, err := excelize.ColumnNumberToName(column)
		if err != nil {
			return plan, err
		}
		if err := book.SetColWidth(sheet.Name, name, name, float64(pixels-5)/7); err != nil {
			return plan, err
		}
	}
	fields, records, err := report.ExpandBindingExpressions(sheet.Computed, fields, records)
	if err != nil {
		return plan, err
	}
	detail := sheet.Detail
	hybrid := detail != nil && sheet.Rule.Mode != ""
	if detail != nil && !hybrid && len(sheet.Scalars) != 0 {
		return plan, apiError{400, "纵向明细模板应使用明细绑定"}
	}
	right, matrixEnd, endErr := excelize.CellNameToCoordinates(sheet.Rule.End)
	if hybrid {
		if endErr != nil || detail.Start <= matrixEnd || right != sheet.Width || sheet.Rule.Mode != "record" {
			return plan, apiError{400, "混合排版要求上方按记录扩列，下方独立扩行"}
		}
	}
	if sheet.Rule.Mode != "" || detail == nil {
		plan, err = report.WriteColumnWorkbook(book, sheet.Name, sheet.Rule, fields, records, sheet.Width, sheet.Height)
		if err != nil {
			return plan, err
		}
		first, _, _ := excelize.CellNameToCoordinates(sheet.Rule.Start)
		shift.CopyColumn = first + 1
		if sheet.Rule.Mode == "block" {
			shift.ColumnBlockWidth = sheet.Rule.BlockWidth
		}
		shift.InsertAfter = right
		shift.ExtraColumns = plan.Width - sheet.Width
		if err := report.WriteColumnScalars(book, sheet.Name, sheet.Rule, sheet.Scalars, fields, records, sheet.Width, sheet.Height, shift.ExtraColumns); err != nil {
			return plan, err
		}
	}
	if detail != nil {
		width := sheet.Width
		if hybrid {
			width = plan.Width
		}
		if err := report.WriteDetailWorkbook(book, sheet.Name, *detail, fields, records, width, sheet.Height); err != nil {
			return plan, err
		}
		rows := report.ConditionShift{BandFrom: detail.Start, BandUntil: detail.End, ExtraRows: (len(records) - 1) * (detail.End - detail.Start + 1)}
		if !hybrid {
			shift = rows
		} else {
			var upper, lower []report.ReportCondition
			for _, rule := range sheet.Conditions {
				start, end, ok := strings.Cut(rule.Range, ":")
				if !ok {
					end = start
				}
				_, top, e1 := excelize.CellNameToCoordinates(start)
				_, bottom, e2 := excelize.CellNameToCoordinates(end)
				if e1 != nil || e2 != nil || top <= matrixEnd && bottom > matrixEnd {
					return plan, apiError{400, "请分别设置上方和下方区域的条件格式"}
				}
				if bottom <= matrixEnd {
					upper = append(upper, rule)
				} else {
					lower = append(lower, rule)
				}
			}
			if err := report.WriteReportConditions(book, sheet.Name, lower, rows, sheet.Width, sheet.Height); err != nil {
				return plan, err
			}
			sheet.Conditions = upper
		}
	}

	return plan, report.WriteReportConditions(book, sheet.Name, sheet.Conditions, shift, sheet.Width, sheet.Height)
}
