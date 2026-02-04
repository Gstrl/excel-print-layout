package excel

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"image"
	"math"
	"path/filepath"
	"strings"
)

type PictureInsertType byte

func (f *File) drawingsWriter() {
	f.Drawings.Range(func(path, d interface{}) bool {
		if d != nil {
			v, _ := xml.Marshal(d.(*xlsxWsDr))
			f.saveFileList(path.(string), v)
		}
		return true
	})
}

func (f *File) GetAllPictures(sheet string) ([]Picture, error) {
	f.mu.Lock()
	ws, err := f.workSheetReader(sheet)
	if err != nil {
		f.mu.Unlock()
		return nil, err
	}
	f.mu.Unlock()

	target := f.getSheetRelationshipsTargetByID(sheet, ws.Drawing.RID)
	drawingXML := strings.TrimPrefix(strings.ReplaceAll(target, "..", "xl"), "/")
	drawingRelationships := strings.ReplaceAll(
		strings.ReplaceAll(drawingXML, "xl/drawings", "xl/drawings/_rels"), ".xml", ".xml.rels")

	pics, err := f.getAllPictures(drawingXML, drawingRelationships)
	if err != nil {
		return nil, err
	}

	return pics, err
}

func (f *File) getAllPictures(drawingXML, drawingRelationships string) (pics []Picture, err error) {
	var wsDr *xlsxWsDr
	if wsDr, _, err = f.drawingParser(drawingXML); err != nil {
		return
	}
	wsDr.mu.Lock()
	defer wsDr.mu.Unlock()

	cond := func(from *xlsxFrom) bool { return true }
	cond2 := func(from *decodeFrom) bool { return true }

	cb := func(a *xdrCellAnchor, r *xlsxRelationship, drawingRelationships string) {
		if pic := f.extractPictureFromAnchor(drawingRelationships, a, r); pic != nil {
			pics = append(pics, *pic)
		}
	}
	cb2 := func(a *decodeCellAnchor, r *xlsxRelationship, drawingRelationships string) {
		if pic := f.extractPictureFromDecodeAnchor(drawingRelationships, a, r); pic != nil {
			pics = append(pics, *pic)
		}
	}

	for _, anchor := range wsDr.TwoCellAnchor {
		f.extractCellAnchor(anchor, drawingRelationships, cond, cb, cond2, cb2)
	}
	for _, anchor := range wsDr.OneCellAnchor {
		f.extractCellAnchor(anchor, drawingRelationships, cond, cb, cond2, cb2)
	}
	return
}

func (f *File) extractPictureFromAnchor(drawingRelationships string, a *xdrCellAnchor, r *xlsxRelationship) *Picture {
	var (
		cx, cy int
		pic    *Picture
	)
	if buffer, _ := f.Pkg.Load(filepath.ToSlash(filepath.Clean("xl/drawings/" + r.Target))); buffer != nil {
		pic = &Picture{
			Extension: filepath.Ext(r.Target),
			File:      buffer.([]byte),
			Format:    &GraphicOptions{ScaleX: defaultDrawingScale, ScaleY: defaultDrawingScale},
		}

		if a.From != nil {
			pic.FromRow = a.From.Row
			pic.FromCol = a.From.Col
			pic.Format.FromOffsetX = int(a.From.ColOff / EMU)
			pic.Format.FromOffsetY = int(a.From.RowOff / EMU)
		}

		if a.To != nil {
			pic.ToRow = a.To.Row
			pic.ToCol = a.To.Col
			pic.Format.ToOffsetX = int(a.To.ColOff / EMU)
			pic.Format.ToOffsetY = int(a.To.RowOff / EMU)

			pic.Format.Positioning = "twoCell"
		} else {
			pic.Format.Positioning = "oneCell"
		}

		if a.Pic != nil {
			cx, cy = a.Pic.SpPr.Xfrm.Ext.Cx, a.Pic.SpPr.Xfrm.Ext.Cy

			pic.Format.LockAspectRatio = a.Pic.NvPicPr.CNvPicPr.PicLocks.NoChangeAspect
			pic.Format.AltText = a.Pic.NvPicPr.CNvPr.Descr
			if a.Pic.NvPicPr.CNvPr.HlinkClick != nil {
				if drawRel := f.getDrawingRelationships(drawingRelationships, a.Pic.NvPicPr.CNvPr.HlinkClick.RID); drawRel != nil {
					pic.Format.Hyperlink = drawRel.Target
					pic.Format.HyperlinkType = "Location"
					if drawRel.TargetMode == "External" {
						pic.Format.HyperlinkType = "External"
					}
				}
			}
		}
		f.calculatePictureScale(pic, cx, cy)
	}
	return pic
}

func (f *File) calculatePictureScale(pic *Picture, cx, cy int) {
	imgCfg, _, err := image.DecodeConfig(bytes.NewReader(pic.File))

	if err != nil || imgCfg.Width <= 0 || imgCfg.Height <= 0 || cx <= 0 || cy <= 0 {
		return
	}
	pic.Format.ScaleX = math.Round(float64(cx)/float64(EMU)/float64(imgCfg.Width)*100) / 100
	pic.Format.ScaleY = math.Round(float64(cy)/float64(EMU)/float64(imgCfg.Height)*100) / 100
	fmt.Println(pic.Format.ScaleX, pic.Format.ScaleY)
}

func (f *File) extractPictureFromDecodeAnchor(drawingRelationships string, a *decodeCellAnchor, r *xlsxRelationship) *Picture {
	var (
		cx, cy int
		pic    *Picture
		target string
	)
	if strings.HasPrefix(r.Target, "/") {
		target = strings.TrimPrefix(r.Target, "/")
	} else {
		target = filepath.ToSlash(filepath.Clean("xl/drawings/" + r.Target))
	}
	if buffer, _ := f.Pkg.Load(target); buffer != nil {
		pic = &Picture{
			Extension: filepath.Ext(target),
			File:      buffer.([]byte),
			Format:    &GraphicOptions{ScaleX: defaultDrawingScale, ScaleY: defaultDrawingScale},
		}

		if a.From != nil {
			pic.FromRow = a.From.Row
			pic.FromCol = a.From.Col
			pic.Format.FromOffsetX = int(a.From.ColOff / EMU)
			pic.Format.FromOffsetY = int(a.From.RowOff / EMU)
		}

		if a.To != nil {
			pic.ToRow = a.To.Row
			pic.ToCol = a.To.Col
			pic.Format.ToOffsetX = int(a.To.ColOff / EMU)
			pic.Format.ToOffsetY = int(a.To.RowOff / EMU)

			pic.Format.Positioning = "twoCell"
		} else {
			pic.Format.Positioning = "oneCell"
		}

		if a.ClientData != nil {
			pic.Format.Locked = &a.ClientData.FLocksWithSheet
			pic.Format.PrintObject = &a.ClientData.FPrintsWithSheet
		}

		if a.Pic != nil {
			cx, cy = a.Pic.SpPr.Xfrm.Ext.Cx, a.Pic.SpPr.Xfrm.Ext.Cy

			pic.Format.LockAspectRatio = a.Pic.NvPicPr.CNvPicPr.PicLocks.NoChangeAspect
			pic.Format.AltText = a.Pic.NvPicPr.CNvPr.Descr
			if a.Pic.NvPicPr.CNvPr.HlinkClick != nil {
				if drawRel := f.getDrawingRelationships(drawingRelationships, a.Pic.NvPicPr.CNvPr.HlinkClick.RID); drawRel != nil {
					pic.Format.Hyperlink = drawRel.Target
					pic.Format.HyperlinkType = "Location"
					if drawRel.TargetMode == "External" {
						pic.Format.HyperlinkType = "External"
					}
				}
			}
		}
		f.calculatePictureScale(pic, cx, cy)
	}
	return pic
}

func (f *File) extractCellAnchor(anchor *xdrCellAnchor, drawingRelationships string,
	cond func(from *xlsxFrom) bool,
	cb func(anchor *xdrCellAnchor, rels *xlsxRelationship, drawingRelationships string),
	cond2 func(from *decodeFrom) bool,
	cb2 func(anchor *decodeCellAnchor, rels *xlsxRelationship, drawingRelationships string),
) {
	var drawRel *xlsxRelationship
	if anchor.GraphicFrame == "" {
		if anchor.From != nil && anchor.Pic != nil {
			if cond(anchor.From) {
				if drawRel = f.getDrawingRelationships(drawingRelationships,
					anchor.Pic.BlipFill.Blip.Embed); drawRel != nil {
					if _, ok := supportedImageTypes[strings.ToLower(filepath.Ext(drawRel.Target))]; ok {
						cb(anchor, drawRel, drawingRelationships)
					}
				}
			}
		}
		return
	}
	f.extractDecodeCellAnchor(anchor, drawingRelationships, cond2, cb2)
}

func (f *File) extractDecodeCellAnchor(anchor *xdrCellAnchor, drawingRelationships string,
	cond func(from *decodeFrom) bool, cb func(anchor *decodeCellAnchor, rels *xlsxRelationship, drawingRelationships string),
) {
	var (
		drawRel      *xlsxRelationship
		deCellAnchor = new(decodeCellAnchor)
	)
	_ = f.xmlNewDecoder(strings.NewReader("<decodeCellAnchor>" + anchor.GraphicFrame + "</decodeCellAnchor>")).Decode(&deCellAnchor)
	if deCellAnchor.From != nil && deCellAnchor.Pic != nil {
		if cond(deCellAnchor.From) {
			if drawRel = f.getDrawingRelationships(drawingRelationships, deCellAnchor.Pic.BlipFill.Blip.Embed); drawRel != nil {
				if _, ok := supportedImageTypes[strings.ToLower(filepath.Ext(drawRel.Target))]; ok {
					cb(deCellAnchor, drawRel, drawingRelationships)
				}
			}
		}
	}
}

func (f *File) getDrawingRelationships(rels, rID string) *xlsxRelationship {
	if drawingRels, _ := f.relsReader(rels); drawingRels != nil {
		drawingRels.mu.Lock()
		defer drawingRels.mu.Unlock()
		for _, v := range drawingRels.Relationships {
			if v.ID == rID {
				return &v
			}
		}
	}
	return nil
}
