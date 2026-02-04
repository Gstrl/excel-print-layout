package print

import (
	"bytes"
	"errors"
	"fmt"
	"github.com/Gstrl/excel-print-layout/excel"
	"image"
)

type ImageContext struct {
	File       *excel.File
	Sheet      string
	PrintScale float64
	Page       excel.Page
	FontSizePx float64
}

type Image struct {
	Data      []byte
	Page      int
	Layout    ImageLayout
	Transform ImageTransform
}

type ImageLayout struct {
	X float64
	Y float64
}

type ImageTransform struct {
	ScaleX float64
	ScaleY float64
}

func ImagesFromExcel(data []byte) ([]Image, error) {
	file, err := excel.OpenReader(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}

	sheet := file.GetSheetName(0)

	excelPics, err := file.GetAllPictures(sheet)
	if err != nil {
		return nil, err
	}

	images, err := excelPicsToImages(file, excelPics, sheet)
	if err != nil {
		return nil, err
	}

	return images, nil
}

func excelPicsToImages(file *excel.File, excelPics []excel.Picture, sheet string) ([]Image, error) {

	printScale, err := file.GetPrintScale(sheet)
	if err != nil {
		return nil, err
	}

	fontSizePx, err := file.GetDefaultFontSizePx()
	if err != nil {
		return nil, err
	}

	pages, err := file.GetPages(sheet, printScale)
	if err != nil {
		return nil, err
	}

	images := make([]Image, 0, len(excelPics))

	for _, excelPic := range excelPics {
		page, ok := excel.FindPageByRow(pages, excelPic.FromRow)
		if !ok {
			err := errors.New("page not found")

			return nil, err
		}

		imageContext := ImageContext{
			File:       file,
			Sheet:      sheet,
			PrintScale: printScale,
			Page:       page,
			FontSizePx: fontSizePx,
		}

		image, err := excelPicToImage(imageContext, excelPic)
		if err != nil {
			return nil, err
		}

		images = append(images, image)
	}

	return images, nil
}

func excelPicToImage(imageContext ImageContext, excelPic excel.Picture) (Image, error) {
	imageTransform, err := getImageTransform(imageContext, excelPic)
	if err != nil {
		return Image{}, err
	}

	imageLayout, err := getImageLayout(imageContext, excelPic)
	if err != nil {
		return Image{}, err
	}

	image := Image{
		Data:      excelPic.File,
		Page:      imageContext.Page.Number,
		Layout:    imageLayout,
		Transform: imageTransform,
	}

	return image, nil
}

func getImageLayout(imageContext ImageContext, excelPic excel.Picture) (ImageLayout, error) {
	x, err := getImageLayoutX(imageContext, excelPic.FromCol, excelPic.Format.FromOffsetX)
	if err != nil {
		return ImageLayout{}, err
	}

	y, err := getImageLayoutY(imageContext, excelPic.FromRow, excelPic.Format.FromOffsetY)
	if err != nil {
		return ImageLayout{}, err
	}

	imageLayout := ImageLayout{
		X: x,
		Y: y,
	}

	return imageLayout, nil
}

func getImageTransform(imageContext ImageContext, excelPic excel.Picture) (ImageTransform, error) {

	switch excelPic.Format.Positioning {
	case oneCellPositioning:
		imageTransform := oneCellPicScale(excelPic)

		return imageTransform, nil
	case twoCellPositioning:
		return twoCellPicScale(imageContext, excelPic)
	default:
		imageTransform := ImageTransform{
			ScaleX: 1,
			ScaleY: 1,
		}

		return imageTransform, nil
	}
}

func oneCellPicScale(excelPic excel.Picture) ImageTransform {
	imageTransform := ImageTransform{
		ScaleX: 1,
		ScaleY: 1,
	}

	if excelPic.Format != nil {
		imageTransform.ScaleX = excelPic.Format.ScaleX
		imageTransform.ScaleY = excelPic.Format.ScaleY
	}

	return imageTransform
}

func twoCellPicScale(imageContext ImageContext, excelPic excel.Picture) (ImageTransform, error) {
	if excelPic.Format == nil {
		return ImageTransform{}, fmt.Errorf("picture format is nil")
	}

	cfg, _, err := image.DecodeConfig(bytes.NewReader(excelPic.File))
	if err != nil {
		return ImageTransform{}, fmt.Errorf("decode image: %w", err)
	}

	imgW := float64(cfg.Width)
	imgH := float64(cfg.Height)

	fromX, err := getImageLayoutX(imageContext, excelPic.FromCol, excelPic.Format.FromOffsetX)
	if err != nil {
		return ImageTransform{}, err
	}

	fromY, err := getImageLayoutY(imageContext, excelPic.FromRow, excelPic.Format.FromOffsetY)
	if err != nil {
		return ImageTransform{}, err
	}

	toX, err := getImageLayoutX(imageContext, excelPic.ToCol, excelPic.Format.ToOffsetX)
	if err != nil {
		return ImageTransform{}, err
	}

	toY, err := getImageLayoutY(imageContext, excelPic.ToRow, excelPic.Format.ToOffsetY)
	if err != nil {
		return ImageTransform{}, err
	}

	targetW := toX - fromX
	targetH := toY - fromY

	if targetW <= 0 || targetH <= 0 {
		return ImageTransform{}, fmt.Errorf("invalid target size")
	}

	scaleX := targetW / imgW
	scaleY := targetH / imgH

	imageTransform := ImageTransform{
		ScaleX: scaleX,
		ScaleY: scaleY,
	}

	return imageTransform, nil
}

func getImageLayoutX(imageContext ImageContext, col, offset int) (float64, error) {
	pageMargins, err := imageContext.File.GetPageMargins(imageContext.Sheet)
	if err != nil {
		return 0, err
	}

	colName, err := excel.ColumnNumberToName(col)
	if err != nil {
		return 0, err
	}

	columnsRangeWidth, err := imageContext.File.GetColumnsRangeWidth(imageContext.Sheet, "A", colName)
	if err != nil {
		return 0, err
	}

	columnsWidthSumPt := excel.ColumnsWidthSumToPt(columnsRangeWidth, imageContext.FontSizePx)

	x := columnsWidthSumPt*imageContext.PrintScale + float64PtrToValue(pageMargins.Left)*inchToPtScale

	x += float64(offset) * pxToPtScale * imageContext.PrintScale

	return x, nil
}

func getImageLayoutY(imageContext ImageContext, row, offset int) (float64, error) {
	pageMargins, err := imageContext.File.GetPageMargins(imageContext.Sheet)
	if err != nil {
		return 0, err
	}

	rowsRangeHeight, err := imageContext.File.GetRowsRangeHeight(imageContext.Sheet, imageContext.Page.RowRange.From, row)
	if err != nil {
		return 0, err
	}

	rowsHeightSum := sumFloat64(rowsRangeHeight)

	y := rowsHeightSum*imageContext.PrintScale + float64PtrToValue(pageMargins.Top)*inchToPtScale

	y += float64(offset) * pxToPtScale * imageContext.PrintScale

	return y, nil
}
