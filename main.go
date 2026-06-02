package main

import (
	"fmt"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/mhatrejeets/ticket-booking-service/db"
	"github.com/mhatrejeets/ticket-booking-service/routes"
)

func main() {
	fmt.Println("Tickex started")
	pool, err := db.Connect()
	if err != nil {
		log.Fatal(err)
	}

	defer pool.Close()
	router := gin.Default()
	routes.SetupRoutes(router)

	router.Run("localhost:8080")
}
