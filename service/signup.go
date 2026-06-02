package service

import (
	"fmt"
	"strings"
	"time"

	"github.com/mhatrejeets/ticket-booking-service/models"
)

func (s *Service) Signup(request models.SignupRequest) (string, error) {
	err:=s.validateEmail(request.Email)
	if err!= nil{
		return "", err
	}
	err = s.validatePhone(request.Phone)
		if err!= nil{
		return "", err
	}

	err=s.validateLocationAndFullName(request.Location, request.FullName)
		if err!= nil{
		return "", err
	}

	err=s.validateUsername(request.Username)
		if err!= nil{
		return "", err
	}

	newUser := models.User{
		Username: request.Username,
		Email: request.Email,
		Phone: request.Phone,
		FullName: request.FullName,
		Location: request.Location,
		Password: request.Password,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),

	}

	err= s.repo.AddUser(newUser)
	if err!= nil{
		return "", err
	}

	return "Signup Sucessful", nil
}

func (s* Service)validatePhone(phone string) error {
	if len(phone) != 10 {
		return fmt.Errorf("Invalid Phone number")
	}
	return nil
}

func (s * Service) validateEmail(email string) error {
	length := len(email)
	if length < 5 {
		return fmt.Errorf("Invalid email")
	}
	if strings.Count(email, "@") != 1 {
		return fmt.Errorf("Invalid email")
	}
	if !strings.Contains(email, ".") {
		return fmt.Errorf("Invalid email")
	}
	if email[0] == '@' || email[0] == '.' || email[length-1] == '@' || email[length-1] == '.' {
		return fmt.Errorf("Invalid email")
	}
	return nil
}

func (s *Service) validateUsername(username string) error {
	if len(username) < 5 {
		return fmt.Errorf("Too short username")
	}
	usernameExists, err := s.repo.IsUniqueUsername(username)
	if err != nil {
		return err
	}
	if usernameExists {
		return fmt.Errorf("Username already exists.")
	}
	return nil
}


func (s *Service)validateLocationAndFullName(location, fullName string)(error){
	if len(location ) < 3 || len(fullName)<6 {
		return fmt.Errorf("Too short username")
	}
	return nil
}