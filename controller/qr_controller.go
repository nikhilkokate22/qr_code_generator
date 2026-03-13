package controller

import (
	"net/http"
	"qr_code_generator/dto"
	"qr_code_generator/service"

	"github.com/gin-gonic/gin"
)

type QRController interface {
	GenerateQR(c *gin.Context)
}

type qRController struct{
	service service.QRService
	
}

func NewQRController(service service.QRService) QRController {
	return &qRController{service}
}

func (q *qRController) GenerateQR(c *gin.Context) {

	var req dto.PersonRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, err.Error())
		return
	}

	pdfBytes, err := q.service.CreateQRPDF(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, err.Error())
		return
	}

	c.Header("Content-Type", "application/zip")
	c.Header("Content-Disposition", "attachment; filename=qr_files.zip")

	c.Data(http.StatusOK, "application/pdf", pdfBytes)
}