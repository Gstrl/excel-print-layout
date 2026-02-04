package excel

import "strings"

func (ws *xlsxWorksheet) mergeOverlapCells() error {
	var (
		err      error
		rectList [][]int
		merged   = true
	)
	for _, cell := range ws.MergeCells.Cells {
		if cell == nil {
			continue
		}
		if cell.rect, err = cell.Rect(); err != nil {
			return err
		}
		rectList = append(rectList, cell.rect)
	}
	for merged {
		merged = false
		var mergedRectList [][]int
		used := make([]bool, len(rectList))
		for i := 0; i < len(rectList); i++ {
			if used[i] {
				continue
			}
			r1 := rectList[i]
			for j := i + 1; j < len(rectList); j++ {
				if used[j] {
					continue
				}
				if r2 := rectList[j]; isOverlap(r1, r2) {
					r1 = []int{min(r1[0], r2[0]), min(r1[1], r2[1]), max(r1[2], r2[2]), max(r1[3], r2[3])}
					merged, used[j] = true, true
				}
			}
			mergedRectList = append(mergedRectList, r1)
		}
		rectList = mergedRectList
	}
	ws.MergeCells.Cells = make([]*xlsxMergeCell, 0, len(rectList))
	for _, r := range rectList {
		ref, _ := coordinatesToRangeRef(r)
		ws.MergeCells.Cells = append(ws.MergeCells.Cells, &xlsxMergeCell{Ref: ref, rect: r})
	}
	ws.MergeCells.Count = len(ws.MergeCells.Cells)
	return err
}

func (mc *xlsxMergeCell) Rect() ([]int, error) {
	var err error
	if mc.rect == nil {
		mergedCellsRef := mc.Ref
		if !strings.Contains(mergedCellsRef, ":") {
			mergedCellsRef += ":" + mergedCellsRef
		}
		mc.rect, err = rangeRefToCoordinates(mergedCellsRef)
	}
	return mc.rect, err
}
