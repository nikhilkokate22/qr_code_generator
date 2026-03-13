package service

import (
	"fmt"
	"qr_code_generator/dto"
	"qr_code_generator/utils"
)

type QRService interface {
	CreateQRPDF(req dto.PersonRequest) ([]byte, error)
}

type qrService struct{}

func NewQRService() QRService {
	return &qrService{}
}

func (s *qrService) CreateQRPDF(req dto.PersonRequest) ([]byte, error) {

	data := fmt.Sprintf(
		"Name:%s Email:%s Phone:%s",
		req.Name,
		req.Email,
		req.Phone,
	)

	pdfBytes, err := utils.GenerateQRPDF(data)
	if err != nil {
		return nil, err
	}

	zipBytes, err := utils.CreateZip(pdfBytes)
	if err != nil {
		return nil, err
	}

	return zipBytes, nil
}