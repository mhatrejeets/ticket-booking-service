package repository

import (
	"context"
	"fmt"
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
