package excel

import (
	"bytes"
	"encoding/xml"
	"strconv"
)

type Cols struct {
	err                                    error
	curCol, totalCols, totalRows, stashCol int
	rawCellValue                           bool
	sheet                                  string
	f                                      *File
	sheetXML                               []byte
	sst                                    *xlsxSST
}

type columnXMLIterator struct {
	err                  error
	cols                 Cols
	cellCol, curRow, row int
}

const (
	excelColumnPaddingPx           = 5
	pxToPtScale                    = 0.75
	defaultColWidth        float64 = 9.140625
	defaultColWidthPixels  float64 = 64
	defaultRowHeight       float64 = 15
	defaultRowHeightPixels float64 = 20
	EMU                    int     = 9525
)

func columnXMLHandler(colIterator *columnXMLIterator, xmlElement *xml.StartElement) {
	colIterator.err = nil
	inElement := xmlElement.Name.Local
	if inElement == "row" {
		colIterator.row++
		for _, attr := range xmlElement.Attr {
			if attr.Name.Local == "r" {
				if colIterator.curRow, colIterator.err = strconv.Atoi(attr.Value); colIterator.err != nil {
					return
				}
				colIterator.row = colIterator.curRow
			}
		}
		colIterator.cols.totalRows = colIterator.row
		colIterator.cellCol = 0
	}
	if inElement == "c" {
		colIterator.cellCol++
		for _, attr := range xmlElement.Attr {
			if attr.Name.Local == "r" {
				if colIterator.cellCol, _, colIterator.err = CellNameToCoordinates(attr.Value); colIterator.err != nil {
					return
				}
			}
		}
		if colIterator.cellCol > colIterator.cols.totalCols {
			colIterator.cols.totalCols = colIterator.cellCol
		}
	}
}

func (f *File) Cols(sheet string) (*Cols, error) {
	if err := checkSheetName(sheet); err != nil {
		return nil, err
	}
	name, ok := f.getSheetXMLPath(sheet)
	if !ok {
		return nil, ErrSheetNotExist{sheet}
	}
	if worksheet, ok := f.Sheet.Load(name); ok && worksheet != nil {
		ws := worksheet.(*xlsxWorksheet)
		ws.mu.Lock()
		defer ws.mu.Unlock()
		output, _ := xml.Marshal(ws)
		f.saveFileList(name, f.replaceNameSpaceBytes(name, output))
	}
	var colIterator columnXMLIterator
	colIterator.cols.sheetXML = f.readBytes(name)
	decoder := f.xmlNewDecoder(bytes.NewReader(colIterator.cols.sheetXML))
	for {
		token, _ := decoder.Token()
		if token == nil {
			break
		}
		switch xmlElement := token.(type) {
		case xml.StartElement:
			columnXMLHandler(&colIterator, &xmlElement)
			if colIterator.err != nil {
				return &colIterator.cols, colIterator.err
			}
		case xml.EndElement:
			if xmlElement.Name.Local == "sheetData" {
				colIterator.cols.f = f
				colIterator.cols.sheet = sheet
				return &colIterator.cols, nil
			}
		}
	}
	return &colIterator.cols, nil
}

// GetColumnsRangeWidth возвращает ширины колонок в указанном диапазоне
// возвращает slice, где индекс = номер колонки (начиная с 0 для startCol)
func (f *File) GetColumnsRangeWidth(sheet, startCol, endCol string) ([]float64, error) {
	start, err := ColumnNameToNumber(startCol)
	if err != nil {
		return nil, err
	}

	end, err := ColumnNameToNumber(endCol)
	if err != nil {
		return nil, err
	}

	if start > end {
		start, end = end, start
	}

	count := end - start + 1
	widths := make([]float64, count)

	f.mu.Lock()
	ws, err := f.workSheetReader(sheet)
	if err != nil {
		f.mu.Unlock()
		return nil, err
	}
	f.mu.Unlock()

	ws.mu.Lock()
	defer ws.mu.Unlock()

	defaultWidth := f.getDefaultColWidth(ws)

	for i := range widths {
		widths[i] = defaultWidth
	}

	if ws.Cols != nil {
		for _, colRange := range ws.Cols.Col {
			if colRange.Width == nil {
				continue
			}

			overlapStart := max(colRange.Min, start)
			overlapEnd := min(colRange.Max, end)

			if overlapStart <= overlapEnd {
				for i := overlapStart; i <= overlapEnd; i++ {
					widths[i-start] = *colRange.Width
				}
			}
		}
	}

	return widths, nil
}

func (f *File) GetLastColumn(sheet string) (string, error) {
	lastCol := "A"

	f.mu.Lock()
	ws, err := f.workSheetReader(sheet)
	if err != nil {
		f.mu.Unlock()
		return lastCol, err
	}
	f.mu.Unlock()

	ws.mu.Lock()
	defer ws.mu.Unlock()

	if ws.Cols != nil && len(ws.Cols.Col) > 0 {
		lastRange := ws.Cols.Col[len(ws.Cols.Col)-1]
		return ColumnNumberToName(lastRange.Max)
	}

	return lastCol, nil
}

func (f *File) getDefaultColWidth(ws *xlsxWorksheet) float64 {
	if ws.SheetFormatPr != nil {
		if ws.SheetFormatPr.DefaultColWidth > 0 {
			return ws.SheetFormatPr.DefaultColWidth
		}
		if ws.SheetFormatPr.BaseColWidth > 0 {
			return float64(ws.SheetFormatPr.BaseColWidth)
		}
	}
	return defaultColWidth
}

func (f *File) getAllColumnsWidth(sheet string) ([]float64, error) {
	lastCol, err := f.GetLastColumn(sheet)
	if err != nil {
		return nil, err
	}

	return f.GetColumnsRangeWidth(sheet, "A", lastCol)
}

func ColumnsWidthSumToPt(columnsWidth []float64, fontSizePx float64) float64 {
	columnsWidthSum := sumFloat64(columnsWidth)

	ColumnsWidthSumPt := (columnsWidthSum*fontSizePx + float64(excelColumnPaddingPx*len(columnsWidth))) * pxToPtScale

	return ColumnsWidthSumPt
}
