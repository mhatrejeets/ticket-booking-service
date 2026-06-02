package main

import (
	"log"

	"github.com/gin-gonic/gin"
	"github.com/mhatrejeets/ticket-booking-service/controller"
	"github.com/mhatrejeets/ticket-booking-service/db"
	"github.com/mhatrejeets/ticket-booking-service/repository"
	"github.com/mhatrejeets/ticket-booking-service/routes"
	"github.com/mhatrejeets/ticket-booking-service/service"
)

func main() {
	log.Println("Tickex started")
	pool, err := db.Connect()
	if err != nil {
		log.Fatal(err)
	}

	defer pool.Close()
	router := gin.Default()
	repo := repository.NewRepository(pool)
	svc := service.NewService(repo)
	ctl := controller.NewController(svc)
	routes.SetupRoutes(router, ctl)

	router.Run("localhost:8080")
}
