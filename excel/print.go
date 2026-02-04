package excel

import (
	"errors"
	page_size "github.com/Gstrl/excel-print-layout/page-size"
	"math"
	"strings"
)

type Page struct {
	Number   int
	RowRange RowRange
}

type RowRange struct {
	From int
	To   int
}

const (
	inchToPtScale       = 72
	pageSplitScaleDelta = 0.01
)

func FindPageByRow(pages []Page, row int) (Page, bool) {
	left := 0
	right := len(pages) - 1

	for left <= right {
		mid := (left + right) / 2
		r := pages[mid].RowRange

		if row < r.From {
			right = mid - 1
		} else if row > r.To {
			left = mid + 1
		} else {
			return pages[mid], true
		}
	}

	return Page{}, false
}

func (f *File) GetPages(sheet string, printScale float64) ([]Page, error) {
	pages, err := f.pagesByBreaks(sheet)
	if err != nil {
		return nil, err
	}

	printScale -= pageSplitScaleDelta

	splitPages, err := f.splitPagesByHeight(sheet, pages, printScale)
	if err != nil {
		return nil, err
	}

	return splitPages, nil
}

func (f *File) pagesByBreaks(sheet string) ([]Page, error) {
	rowPageBreaks, err := f.GetRowPageBreaks(sheet)
	if err != nil {
		return nil, err
	}

	totalRows, err := f.GetLastRow(sheet)
	if err != nil {
		return nil, err
	}

	pages := make([]Page, 0, len(rowPageBreaks)+1)
	pageNumber := 1

	start := 1

	for _, br := range rowPageBreaks {
		end := br - 1

		if end >= start {
			pages = append(pages, Page{
				Number: pageNumber,
				RowRange: RowRange{
					From: start,
					To:   end,
				},
			})
			pageNumber++
		}

		start = br
	}

	if start <= totalRows {
		pages = append(pages, Page{
			Number: pageNumber,
			RowRange: RowRange{
				From: start,
				To:   totalRows,
			},
		})
	}

	return pages, nil
}

func (f *File) splitPagesByHeight(sheet string, pages []Page, printScale float64) ([]Page, error) {
	allRowsHeight, err := f.getAllRowsHeight(sheet)
	if err != nil {
		return nil, err
	}

	pageLayout, err := f.GetPageLayout(sheet)
	if err != nil {
		return nil, err
	}

	pageSizePt, err := pageLayout.getPrintPageSizePt()
	if err != nil {
		return nil, err
	}

	pageMargins, err := f.GetPageMargins(sheet)
	if err != nil {
		return nil, err
	}

	printPageHeight := pageSizePt.Height -
		float64PtrToValue(pageMargins.Top)*inchToPtScale -
		float64PtrToValue(pageMargins.Bottom)*inchToPtScale

	var result []Page
	pageNumber := 1

	for _, p := range pages {
		start := p.RowRange.From
		end := p.RowRange.To
		currentHeight := 0.0
		pageStart := start

		for row := start; row <= end; row++ {
			h := allRowsHeight[row-1] * printScale

			if currentHeight+h > printPageHeight {
				if pageStart <= row-1 {
					result = append(result, Page{
						Number: pageNumber,
						RowRange: RowRange{
							From: pageStart,
							To:   row - 1,
						},
					})

					pageNumber++
				}

				pageStart = row
				currentHeight = 0
			}

			currentHeight += h
		}

		if pageStart <= end {
			result = append(result, Page{
				Number: pageNumber,
				RowRange: RowRange{
					From: pageStart,
					To:   end,
				},
			})
			pageNumber++
		}
	}

	return result, nil
}

func (f *File) GetPrintScale(sheet string) (float64, error) {
	pageLayout, err := f.GetPageLayout(sheet)
	if err != nil {
		return 0, err
	}

	if pageLayout.fitToWidthCondition() || pageLayout.fitToHeightCondition() {
		printScale, err := pageLayout.fitToPrintScale(f, sheet)
		if err != nil {
			return 0, err
		}
		printScale = math.Floor(printScale*100) / 100
		return printScale, nil
	}

	printScale := pageLayout.adjustToPrintScale()
	printScale = math.Floor(printScale*100) / 100

	return printScale, nil
}

func (p *PageLayoutOptions) adjustToPrintScale() float64 {
	adjustTo := uintPtrToValue(p.AdjustTo)

	printScale := float64(adjustTo) / 100

	return printScale
}

func (p *PageLayoutOptions) fitToPrintScale(file *File, sheet string) (float64, error) {
	fitWidth := p.fitToWidthCondition()
	fitHeight := p.fitToHeightCondition()

	switch {
	case fitWidth && fitHeight:
		widthScale, err := p.fitToWidthPrintScale(file, sheet)
		if err != nil {
			return 0, err
		}

		heightScale, err := p.fitToHeightPrintScale(file, sheet)
		if err != nil {
			return 0, err
		}

		return min(widthScale, heightScale), nil

	case fitWidth:
		return p.fitToWidthPrintScale(file, sheet)

	case fitHeight:
		return p.fitToHeightPrintScale(file, sheet)

	default:
		return 0, nil
	}
}

func (p *PageLayoutOptions) fitToWidthPrintScale(file *File, sheet string) (float64, error) {
	allColumnsWidth, err := file.getAllColumnsWidth(sheet)
	if err != nil {
		return 0, err
	}

	fontSizePx, err := file.GetDefaultFontSizePx()
	if err != nil {
		return 0, err
	}

	pageSizePt, err := p.getPrintPageSizePt()
	if err != nil {
		return 0, err
	}

	pageMargins, err := file.GetPageMargins(sheet)
	if err != nil {
		return 0, err
	}

	widthPtScaled := pageSizePt.Width - float64PtrToValue(pageMargins.Left)*inchToPtScale - float64PtrToValue(pageMargins.Right)*inchToPtScale

	widthPtNoScale := ColumnsWidthSumToPt(allColumnsWidth, fontSizePx)

	printScale := widthPtScaled / widthPtNoScale

	return printScale, nil
}

func (p *PageLayoutOptions) fitToHeightPrintScale(file *File, sheet string) (float64, error) {
	pageSizePt, err := p.getPrintPageSizePt()
	if err != nil {
		return 0, err
	}

	pageMargins, err := file.GetPageMargins(sheet)
	if err != nil {
		return 0, err
	}

	allRowsHeight, err := file.getAllRowsHeight(sheet)
	if err != nil {
		return 0, err
	}

	sumAllRowsHeight := sumFloat64(allRowsHeight)

	printScale := (pageSizePt.Height - float64PtrToValue(pageMargins.Top)*inchToPtScale - float64PtrToValue(pageMargins.Bottom)*inchToPtScale) / sumAllRowsHeight

	return printScale, nil
}

func (p *PageLayoutOptions) fitToWidthCondition() bool {
	return intPtrToValue(p.FitToWidth) != 0
}

func (p *PageLayoutOptions) fitToHeightCondition() bool {
	return intPtrToValue(p.FitToHeight) != 0
}

func (p *PageLayoutOptions) getPrintPageSizePt() (page_size.PageSize, error) {
	if p.Size == nil {
		return page_size.PageSize{}, errors.New("page size is nil")
	}

	pageSize, err := page_size.GetPageSize(intPtrToValue(p.Size))
	if err != nil {
		return page_size.PageSize{}, err
	}

	pageSizePt := pageSize.ToPt()

	fitToWidth := intPtrToValue(p.FitToWidth)
	if fitToWidth < 1 {
		fitToWidth = 1
	}

	fitToHeight := intPtrToValue(p.FitToHeight)
	if fitToHeight < 1 {
		fitToHeight = 1
	}

	pageSizeScalePt := page_size.PageSize{
		Width:  pageSizePt.Width * float64(fitToWidth),
		Height: pageSizePt.Height * float64(fitToHeight),
	}

	if p.Orientation != nil && strings.EqualFold(*p.Orientation, "landscape") {
		pageSizeScalePt.Width, pageSizeScalePt.Height =
			pageSizeScalePt.Height, pageSizeScalePt.Width
	}

	return pageSizeScalePt, nil
}

func snap(v float64) float64 {
	return math.Round(v*100) / 100 // 0.01 pt
}
