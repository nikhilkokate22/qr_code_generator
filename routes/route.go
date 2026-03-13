package routes

import (
	"qr_code_generator/app"
	"qr_code_generator/controller"
	"qr_code_generator/service"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(r *gin.Engine, app *app.App) {
	qrService := service.NewQRService()
	qrController := controller.NewQRController(qrService)

	api := r.Group("/api")

	{
		api.POST("/generate-qr", qrController.GenerateQR)
	}
}