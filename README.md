excel-print-layout — Go-библиотека для извлечения изображений из Excel с позицией и масштабом.

```go
type Image struct {
    Data      []byte
    Page      int
    Layout    ImageLayout
    Transform ImageTransform
}

type ImageLayout struct {
    X, Y float64
}

type ImageTransform struct {
    ScaleX, ScaleY float64
}

func ImagesFromExcel(data []byte) ([]Image, error)
```