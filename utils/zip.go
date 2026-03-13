package utils

import (
	"archive/zip"
	"bytes"
)

func CreateZip(pdfBytes []byte) ([]byte, error) {

	var zipBuffer bytes.Buffer

	zipWriter := zip.NewWriter(&zipBuffer)

	file, err := zipWriter.Create("qr_code.pdf")
	if err != nil {
		return nil, err
	}

	_, err = file.Write(pdfBytes)
	if err != nil {
		return nil, err
	}

	err = zipWriter.Close()
	if err != nil {
		return nil, err
	}

	return zipBuffer.Bytes(), nil
}