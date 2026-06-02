package controller

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/mhatrejeets/ticket-booking-service/models"
	"github.com/mhatrejeets/ticket-booking-service/service"
)

func Health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"msg": "Server working healthy.",
	})
}

func Signup(c *gin.Context) {
	var request models.Signup
	err := c.ShouldBindBodyWithJSON(&request)
	if err != nil {
		c.JSON(http.StatusBadRequest,
			gin.H{"msg": "Invalid request."})
	}
	msg, err := service.Signup(request)
	if err != nil {
		c.JSON(http.StatusInternalServerError,
			gin.H{"msg": err})
	}

	c.JSON(http.StatusOK,
	gin.H{
		"msg": msg,
	})

}
