package exporter

import (
	"fmt"

	"github.com/xuri/excelize/v2"
)

// WriteSheet 将二维数据写入 Excel 并返回字节。
func WriteSheet(headers []string, rows []map[string]any) ([]byte, error) {
	file := excelize.NewFile()
	sheetName := "Sheet1"
	for col, header := range headers {
		cell, _ := excelize.CoordinatesToCellName(col+1, 1)
		file.SetCellValue(sheetName, cell, header)
	}
	for rowIdx, data := range rows {
		for colIdx, header := range headers {
			cell, _ := excelize.CoordinatesToCellName(colIdx+1, rowIdx+2)
			file.SetCellValue(sheetName, cell, data[header])
		}
	}
	buffer, err := file.WriteToBuffer()
	if err != nil {
		return nil, fmt.Errorf("写入 Excel 失败: %w", err)
	}
	return buffer.Bytes(), nil
}
