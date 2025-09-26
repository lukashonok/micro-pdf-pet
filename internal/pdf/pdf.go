package pdf

import (
	"bytes"
	"fmt"

	"github.com/signintech/gopdf"
)

type PDFGenerator struct {
	fontPath string
}

func NewPDFGenerator(fontPath string) *PDFGenerator {
	return &PDFGenerator{fontPath: fontPath}
}

func (p *PDFGenerator) GeneratePDF(title, author string) (*bytes.Buffer, error) {
	// Create a new PDF
	pdf := gopdf.GoPdf{}
	pdf.Start(gopdf.Config{PageSize: *gopdf.PageSizeA4})
	pdf.AddPage()

	// Register TTF font
	if err := pdf.AddTTFFont("custom", p.fontPath); err != nil {
		return nil, fmt.Errorf("add font: %w", err)
	}
	if err := pdf.SetFont("custom", "", 18); err != nil {
		return nil, fmt.Errorf("set font: %w", err)
	}

	// Write Title
	pdf.SetX(40)
	pdf.SetY(80)
	pdf.Cell(nil, "Title: "+title)

	// Write Author
	if err := pdf.SetFont("custom", "", 14); err != nil {
		return nil, fmt.Errorf("set font: %w", err)
	}
	pdf.SetX(40)
	pdf.SetY(110)
	pdf.Cell(nil, "Author: "+author)

	// Output to buffer
	var buf bytes.Buffer
	if err := pdf.Write(&buf); err != nil {
		return nil, fmt.Errorf("write pdf: %w", err)
	}
	return &buf, nil
}
