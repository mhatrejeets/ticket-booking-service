package controller

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/mhatrejeets/ticket-booking-service/service"
)

type Controller struct {
	svc *service.Service
}

func NewController(svc *service.Service) *Controller {
	return &Controller{svc: svc}
}

func Health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"msg": "Server working healthy.",
	})
}
