package utils

import (
	"bytes"

	"github.com/jung-kurt/gofpdf"
	"github.com/skip2/go-qrcode"
)

func GenerateQRPDF(data string) ([]byte, error) {

	qr, err := qrcode.Encode(data, qrcode.Medium, 256)
	if err != nil {
		return nil, err
	}

	pdf := gofpdf.New("P", "mm", "A4", "")
	pdf.AddPage()

	opt := gofpdf.ImageOptions{
		ImageType: "PNG",
	}

	pdf.RegisterImageOptionsReader("qr", opt, bytes.NewReader(qr))

	pdf.SetFont("Arial", "B", 16)
	pdf.Cell(40, 20, "QR Code")

	pdf.ImageOptions("qr", 80, 40, 50, 50, false, opt, 0, "")

	var buf bytes.Buffer

	err = pdf.Output(&buf)
	if err != nil {
		return nil, err
	}

	return buf.Bytes(), nil
}