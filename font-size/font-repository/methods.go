package font_repository

import (
	"fmt"
	"golang.org/x/image/font/opentype"
	"os"
)

func getFontPath(name string) string {
	const fontBasePath = "font-size/font-repository/fonts/"

	fontFiles := map[string]string{
		calibriFileName: "calibri.ttf",
	}

	filename, ok := fontFiles[name]
	if ok {
		return fontBasePath + filename
	}

	return ""
}

func GetFont(name string) (*opentype.Font, error) {
	path := getFontPath(name)
	if path == "" {
		return nil, fmt.Errorf("font %s not found", name)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	return opentype.Parse(data)
}
