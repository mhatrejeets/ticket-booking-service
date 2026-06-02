package controller

import (
	"fmt"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/mhatrejeets/ticket-booking-service/models"
)

func (ctl *Controller) Signup(c *gin.Context) {
	var request models.SignupRequest
	err := c.ShouldBindBodyWithJSON(&request)
	if err != nil {
		log.Printf("Error in parsing request body: %v", err)
		c.JSON(http.StatusBadRequest,
			gin.H{"msg1": "Invalid request."})
		return
	}
	msg, err := ctl.svc.Signup(request)
	if err != nil {
		log.Printf("Error in signup: %v for user %s", err, request.Username)
		c.JSON(http.StatusInternalServerError,
			gin.H{"msg2": fmt.Sprintf("Signup failed: %v", err)})

		return
	}

	log.Printf("Signup successful for user %s", request.Username)
	c.JSON(http.StatusOK,
		gin.H{
			"msg3": msg,
		})

}
