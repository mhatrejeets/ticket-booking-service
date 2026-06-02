package service

import "github.com/mhatrejeets/ticket-booking-service/repository"

type Service struct {
	repo *repository.Repository
}

func NewService(repo *repository.Repository) *Service {
	return &Service{repo: repo}
}
