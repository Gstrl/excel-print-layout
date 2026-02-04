package excel

import (
	"errors"
	"fmt"
)

type ErrSheetNotExist struct{ SheetName string }

var ErrOptionsUnzipSizeLimit = errors.New("the value of UnzipSizeLimit should be greater than or equal to UnzipXMLSizeLimit")

var ErrUnknownEncryptMechanism = errors.New("unknown encryption mechanism")

var ErrColumnNumber = fmt.Errorf("the column number must be greater than or equal to %d and less than or equal to %d", MinColumns, MaxColumns)

var ErrPasswordLengthInvalid = errors.New("password length invalid")

var ErrWorkbookFileFormat = errors.New("unsupported workbook file format")

var ErrUnsupportedEncryptMechanism = errors.New("unsupported encryption mechanism")

var ErrSheetNameLength = fmt.Errorf("the sheet name length exceeds the %d characters limit", MaxSheetNameLength)

var ErrCoordinates = errors.New("coordinates length must be 4")

var ErrUnsupportedNumberFormat = errors.New("unsupported number format token")

var ErrSheetNameInvalid = errors.New("the sheet can not contain any of the characters :\\/?*[or]")

var ErrSheetNameBlank = errors.New("the sheet name can not be blank")

var ErrParameterInvalid = errors.New("parameter is invalid")

var ErrWorkbookPassword = errors.New("the supplied open workbook password is not correct")

var ErrSheetNameSingleQuote = errors.New("the first or last character of the sheet name can not be a single quote")

var ErrMaxRows = errors.New("row number exceeds maximum limit")

func (err ErrSheetNotExist) Error() string {
	return fmt.Sprintf("sheet %s does not exist", err.SheetName)
}

func newInvalidCellNameError(cell string) error {
	return fmt.Errorf("invalid cell name %q", cell)
}

func newCoordinatesToCellNameError(col, row int) error {
	return fmt.Errorf("invalid cell reference [%d, %d]", col, row)
}

func newUnzipSizeLimitError(unzipSizeLimit int64) error {
	return fmt.Errorf("unzip size exceeds the %d bytes limit", unzipSizeLimit)
}

func newInvalidColumnNameError(col string) error {
	return fmt.Errorf("invalid column name %q", col)
}

func newCellNameToCoordinatesError(cell string, err error) error {
	return fmt.Errorf("cannot convert cell %q to coordinates: %v", cell, err)
}

func newNotWorksheetError(name string) error {
	return fmt.Errorf("sheet %s is not a worksheet", name)
}
