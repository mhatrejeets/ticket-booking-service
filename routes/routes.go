package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/mhatrejeets/ticket-booking-service/controller"
)

func SetupRoutes(router *gin.Engine, ctl *controller.Controller) {
	router.GET("/health", controller.Health)
	router.POST("/signup", ctl.Signup)
}
