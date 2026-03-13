package main

import (
	"log"
	"qr_code_generator/app"
	"qr_code_generator/controller"
	"qr_code_generator/routes"
	"qr_code_generator/service"

	"github.com/gin-gonic/gin"
)

func main() {

	r := gin.Default()

	qrService := service.NewQRService()
	qrController := controller.NewQRController(qrService)

	app := &app.App{
		QRController: qrController,
	}

	routes.RegisterRoutes(r, app)

	log.Println("Server running on port", "8080")
	r.Run(":" + "8080")
}

