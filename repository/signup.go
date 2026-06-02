package repository

import (
	"context"
	"fmt"

	"github.com/mhatrejeets/ticket-booking-service/models"
)

func (repo *Repository) IsUniqueUsername(username string) (bool, error) {
	var exists bool

	query := `
	SELECT EXISTS (
		SELECT 1 FROM users 
		Where username = $1
	)
	`
	err := repo.db.QueryRow(
		context.Background(),
		query,
		username,
	).Scan(&exists)
	if err!= nil {
		return true, fmt.Errorf("Something went wrong with error : %s", err)
	}

	return exists, nil
}


func (repo *Repository) AddUser(user models.User)error{
	query := `
	INSERT INTO users (username, email, phone, location, full_name, password, created_at, updated_at) 
	VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`
	_, err := repo.db.Exec(
		context.Background(),
		query,
		user.Username,
		user.Email,
		user.Phone,
		user.Location,
		user.FullName,
		user.Password,
		user.CreatedAt,
		user.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("Something went wrong with error : %s", err)
	}
	return nil
}