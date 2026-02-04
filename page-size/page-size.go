package page_size

import "fmt"

type PageSize struct {
	Width    float64
	Height   float64
	unitType int
}

func GetPageSize(sizeID int) (PageSize, error) {
	switch sizeID {
	case PageSizeLetter, PageSizeLetterSmall:
		return PageSize{Width: 8.5, Height: 11, unitType: UnitInch}, nil
	case PageSizeTabloid:
		return PageSize{Width: 11, Height: 17, unitType: UnitInch}, nil
	case PageSizeLedger:
		return PageSize{Width: 17, Height: 11, unitType: UnitInch}, nil
	case PageSizeLegal:
		return PageSize{Width: 8.5, Height: 14, unitType: UnitInch}, nil
	case PageSizeStatement:
		return PageSize{Width: 5.5, Height: 8.5, unitType: UnitInch}, nil
	case PageSizeExecutive:
		return PageSize{Width: 7.25, Height: 10.5, unitType: UnitInch}, nil
	case PageSizeA3:
		return PageSize{Width: 297, Height: 420, unitType: UnitMM}, nil
	case PageSizeA4, PageSizeA4Small:
		return PageSize{Width: 210, Height: 297, unitType: UnitMM}, nil
	case PageSizeA5:
		return PageSize{Width: 148, Height: 210, unitType: UnitMM}, nil
	case PageSizeB4:
		return PageSize{Width: 250, Height: 353, unitType: UnitMM}, nil
	case PageSizeB5:
		return PageSize{Width: 176, Height: 250, unitType: UnitMM}, nil
	case PageSizeFolio:
		return PageSize{Width: 8.5, Height: 13, unitType: UnitInch}, nil
	case PageSizeQuarto:
		return PageSize{Width: 215, Height: 275, unitType: UnitMM}, nil
	case PageSize10x14:
		return PageSize{Width: 10, Height: 14, unitType: UnitInch}, nil
	case PageSize11x17:
		return PageSize{Width: 11, Height: 17, unitType: UnitInch}, nil
	default:
		return PageSize{}, fmt.Errorf("unknown page size: %d", sizeID)
	}
}

func (p PageSize) ToPt() PageSize {
	switch p.unitType {
	case UnitMM:
		return PageSize{
			Width:    p.Width * 2.83465,
			Height:   p.Height * 2.83465,
			unitType: UnitPoints,
		}
	case UnitInch:
		return PageSize{
			Width:    p.Width * 72,
			Height:   p.Height * 72,
			unitType: UnitPoints,
		}
	case UnitPoints:
		fallthrough
	default:
		return PageSize{
			Width:    p.Width,
			Height:   p.Height,
			unitType: UnitPoints,
		}
	}
}
