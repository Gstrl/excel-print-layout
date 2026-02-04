package font_size

import (
	"errors"
	font_repository "github.com/Gstrl/excel-print-layout/font-size/font-repository"
	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
)

// PtToPx возвращает ширину цифры '0' для указанного шрифта и размера
// name - название шрифта (например, "Calibri", "Arial")
// sizePt - размер шрифта в пунктах (points)
// Возвращает ширину в пикселях при стандартном DPI (96)
func PtToPx(name string, sizePt float64) (float64, error) {
	_font, err := font_repository.GetFont(name)
	if err != nil {
		return 0, err
	}

	face, err := opentype.NewFace(_font, &opentype.FaceOptions{
		Size:    sizePt,
		DPI:     dpi,
		Hinting: font.HintingFull,
	})
	if err != nil {
		return 0, err
	}
	defer face.Close()

	advance, ok := face.GlyphAdvance('0')
	if !ok {
		return 0, errors.New("glyph not found")
	}

	sizePx := float64(advance) / pxScale

	return sizePx, nil
}
