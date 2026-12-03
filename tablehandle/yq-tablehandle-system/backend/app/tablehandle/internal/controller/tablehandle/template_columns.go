package tablehandle

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/xuri/excelize/v2"
)

func deleteBlankTemplateColumn(req *ghttp.Request) {
	req.Body = http.MaxBytesReader(req.Response.RawWriter(), req.Body, 9<<20)
	file, header, err := req.Request.FormFile("file")
	if req.Request.MultipartForm != nil {
		defer req.Request.MultipartForm.RemoveAll()
	}
	if err != nil {
		writeJSON(req, 400, map[string]string{"error": "请选择 XLSX 工作簿"})
		return
	}
	defer file.Close()
	if header.Size > 8<<20 {
		writeJSON(req, 400, map[string]string{"error": "工作簿不能超过 8 MB"})
		return
	}
	original, err := io.ReadAll(file)
	if err != nil {
		writeJSON(req, 400, map[string]string{"error": "无法读取工作簿"})
		return
	}
	result, err := removeBlankTemplateColumn(original, req.Request.FormValue("sheet"), req.Request.FormValue("column"))
	if err != nil {
		var invalid apiError
		if errors.As(err, &invalid) {
			writeJSON(req, invalid.status, map[string]string{"error": invalid.message})
		} else {
			writeJSON(req, 500, map[string]string{"error": "工作簿处理失败，请重试"})
		}
		return
	}
	writeJSON(req, 200, map[string][]byte{"workbook": result})
}

func removeBlankTemplateColumn(original []byte, sheet, column string) ([]byte, error) {
	position, err := excelize.ColumnNameToNumber(column)
	canonical, _ := excelize.ColumnNumberToName(position)
	if err != nil || canonical != column {
		return nil, apiError{400, "请输入有效列字母，例如 B 或 AA"}
	}
	book, err := excelize.OpenReader(bytes.NewReader(original), openOptions)
	if err != nil {
		return nil, apiError{400, "无法读取 XLSX 工作簿"}
	}
	defer book.Close()
	if index, err := book.GetSheetIndex(sheet); err != nil || index < 0 {
		return nil, apiError{400, "找不到要编辑的工作表"}
	}
	rows, err := book.GetRows(sheet, excelize.Options{RawCellValue: true})
	if err != nil {
		return nil, err
	}
	for row, cells := range rows {
		if len(cells) >= position && cells[position-1] != "" {
			return nil, apiError{400, fmt.Sprintf("%s%d 有内容，只能删除空白列", column, row+1)}
		}
	}
	merges, err := book.GetMergeCells(sheet)
	if err != nil {
		return nil, err
	}
	for _, merge := range merges {
		left, _, _ := excelize.CellNameToCoordinates(merge.GetStartAxis())
		right, _, _ := excelize.CellNameToCoordinates(merge.GetEndAxis())
		if left <= position && position <= right {
			return nil, apiError{400, fmt.Sprintf("%s 列穿过合并区域 %s:%s", column, merge.GetStartAxis(), merge.GetEndAxis())}
		}
	}
	comments, err := book.GetComments(sheet)
	if err != nil {
		return nil, err
	}
	pictures, err := book.GetPictureCells(sheet)
	if err != nil {
		return nil, err
	}
	for _, comment := range comments {
		pictures = append(pictures, comment.Cell)
	}
	for _, address := range pictures {
		at, _, _ := excelize.CellNameToCoordinates(address)
		if at == position {
			return nil, apiError{400, fmt.Sprintf("%s 有图片或批注，只能删除空白列", address)}
		}
	}
	if err := checkColumnRemovalReferences(original); err != nil {
		return nil, err
	}
	if err := book.RemoveCol(sheet, column); err != nil {
		return nil, err
	}
	output, err := book.WriteToBuffer()
	if err != nil {
		return nil, err
	}
	return output.Bytes(), nil
}

func checkColumnRemovalReferences(original []byte) error {
	archive, err := zip.NewReader(bytes.NewReader(original), int64(len(original)))
	if err != nil {
		return apiError{400, "无法读取 XLSX 工作簿"}
	}
	for _, entry := range archive.File {
		if strings.HasPrefix(entry.Name, "xl/charts/") && strings.HasSuffix(entry.Name, ".xml") {
			return apiError{400, "工作簿包含图表引用，暂不支持在线删列"}
		}
		if entry.Name != "xl/workbook.xml" && !(strings.HasPrefix(entry.Name, "xl/worksheets/") && strings.HasSuffix(entry.Name, ".xml") && !strings.Contains(entry.Name, "/_rels/")) {
			continue
		}
		if err := checkColumnRemovalXML(entry); err != nil {
			return err
		}
	}
	return nil
}

func checkColumnRemovalXML(entry *zip.File) error {
	reader, err := entry.Open()
	if err != nil {
		return err
	}
	defer reader.Close()
	decoder := xml.NewDecoder(reader)
	for {
		token, err := decoder.Token()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return apiError{400, "工作簿结构无法验证"}
		}
		element, ok := token.(xml.StartElement)
		if !ok {
			continue
		}
		switch element.Name.Local {
		case "sheetProtection", "workbookProtection":
			return apiError{400, "工作簿包含 Excel 保护，暂不支持在线删列"}
		case "f", "formula", "formula1", "formula2", "tableParts":
			return apiError{400, "工作簿包含公式或表格引用，暂不支持在线删列"}
		}
	}
}
