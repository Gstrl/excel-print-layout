package excel

import (
	"bytes"
	"encoding/xml"
	font_size "github.com/Gstrl/excel-print-layout/font-size"
	"io"
)

func (f *File) themeWriter() {
	newColor := func(c *decodeCTColor) xlsxCTColor {
		return xlsxCTColor{ScrgbClr: c.ScrgbClr, SrgbClr: c.SrgbClr, HslClr: c.HslClr, SysClr: c.SysClr, SchemeClr: c.SchemeClr, PrstClr: c.PrstClr}
	}
	newFontScheme := func(c *decodeFontCollection) xlsxFontCollection {
		return xlsxFontCollection{Latin: c.Latin, Ea: c.Ea, Cs: c.Cs, Font: c.Font, ExtLst: c.ExtLst}
	}
	if f.Theme != nil {
		output, _ := xml.Marshal(xlsxTheme{XMLNSa: NameSpaceDrawingML.Value, XMLNSr: SourceRelationship.Value, Name: f.Theme.Name, ThemeElements: xlsxBaseStyles{ClrScheme: xlsxColorScheme{Name: f.Theme.ThemeElements.ClrScheme.Name, Dk1: newColor(&f.Theme.ThemeElements.ClrScheme.Dk1), Lt1: newColor(&f.Theme.ThemeElements.ClrScheme.Lt1), Dk2: newColor(&f.Theme.ThemeElements.ClrScheme.Dk2), Lt2: newColor(&f.Theme.ThemeElements.ClrScheme.Lt2), Accent1: newColor(&f.Theme.ThemeElements.ClrScheme.Accent1), Accent2: newColor(&f.Theme.ThemeElements.ClrScheme.Accent2), Accent3: newColor(&f.Theme.ThemeElements.ClrScheme.Accent3), Accent4: newColor(&f.Theme.ThemeElements.ClrScheme.Accent4), Accent5: newColor(&f.Theme.ThemeElements.ClrScheme.Accent5), Accent6: newColor(&f.Theme.ThemeElements.ClrScheme.Accent6), Hlink: newColor(&f.Theme.ThemeElements.ClrScheme.Hlink), FolHlink: newColor(&f.Theme.ThemeElements.ClrScheme.FolHlink), ExtLst: f.Theme.ThemeElements.ClrScheme.ExtLst}, FontScheme: xlsxFontScheme{Name: f.Theme.ThemeElements.FontScheme.Name, MajorFont: newFontScheme(&f.Theme.ThemeElements.FontScheme.MajorFont), MinorFont: newFontScheme(&f.Theme.ThemeElements.FontScheme.MinorFont), ExtLst: f.Theme.ThemeElements.FontScheme.ExtLst}, FmtScheme: xlsxStyleMatrix{Name: f.Theme.ThemeElements.FmtScheme.Name, FillStyleLst: f.Theme.ThemeElements.FmtScheme.FillStyleLst, LnStyleLst: f.Theme.ThemeElements.FmtScheme.LnStyleLst, EffectStyleLst: f.Theme.ThemeElements.FmtScheme.EffectStyleLst, BgFillStyleLst: f.Theme.ThemeElements.FmtScheme.BgFillStyleLst}, ExtLst: f.Theme.ThemeElements.ExtLst}, ObjectDefaults: f.Theme.ObjectDefaults, ExtraClrSchemeLst: f.Theme.ExtraClrSchemeLst, CustClrLst: f.Theme.CustClrLst, ExtLst: f.Theme.ExtLst})
		f.saveFileList(defaultXMLPathTheme, f.replaceNameSpaceBytes(defaultXMLPathTheme, output))
	}
}

func (f *File) stylesReader() (*xlsxStyleSheet, error) {
	if f.Styles == nil {
		f.Styles = new(xlsxStyleSheet)
		if err := f.xmlNewDecoder(bytes.NewReader(namespaceStrictToTransitional(f.readXML(defaultXMLPathStyles)))).Decode(f.Styles); err != nil && err != io.EOF {
			return f.Styles, err
		}
	}
	return f.Styles, nil
}

func (f *File) themeReader() (*decodeTheme, error) {
	if _, ok := f.Pkg.Load(defaultXMLPathTheme); !ok {
		return nil, nil
	}
	theme := decodeTheme{}
	if err := f.xmlNewDecoder(bytes.NewReader(namespaceStrictToTransitional(f.readXML(defaultXMLPathTheme)))).Decode(&theme); err != nil && err != io.EOF {
		return &theme, err
	}
	return &theme, nil
}

func (f *File) sharedStringsWriter() {
	if f.SharedStrings != nil {
		output, _ := xml.Marshal(f.SharedStrings)
		f.saveFileList(defaultXMLPathSharedStrings, f.replaceNameSpaceBytes(defaultXMLPathSharedStrings, output))
	}
}

func (f *File) styleSheetWriter() {
	if f.Styles != nil {
		output, _ := xml.Marshal(f.Styles)
		f.saveFileList(defaultXMLPathStyles, f.replaceNameSpaceBytes(defaultXMLPathStyles, output))
	}
}

type FontInfo struct {
	Name string
	Size float64
}

func (f *File) GetDefaultFontSizePx() (float64, error) {
	fontInfo, err := f.GetDefaultFontInfo()
	if err != nil {
		return 0, err
	}

	fontSizePx, err := font_size.PtToPx(fontInfo.Name, fontInfo.Size)
	if err != nil {
		return 0, err
	}

	return fontSizePx, nil
}

func (f *File) GetDefaultFontInfo() (FontInfo, error) {
	info := FontInfo{
		Name: "Calibri",
		Size: 11.0,
	}

	font, err := f.readDefaultFont()
	if err != nil {
		return info, err
	}

	if font.Name.Val != nil && *font.Name.Val != "" {
		info.Name = *font.Name.Val
	}

	if font.Sz.Val != nil && *font.Sz.Val > 0 {
		info.Size = *font.Sz.Val
	}

	return info, nil
}

func (f *File) readDefaultFont() (*xlsxFont, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	s, err := f.stylesReader()
	if err != nil {
		return nil, err
	}
	return s.Fonts.Font[0], err
}
