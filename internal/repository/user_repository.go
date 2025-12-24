package repository

import (
	"database/sql"
	"errors"

	"gobot/internal/database"
	"gobot/internal/models"
)

type UserRepository struct{}

func NewUserRepository() *UserRepository {
	return &UserRepository{}
}

func (r *UserRepository) Create(email, passwordHash string) (*models.User, error) {
	query := `
		INSERT INTO users (email, password_hash, plan)
		VALUES ($1, $2, $3)
		RETURNING id, email, plan, created_at, updated_at
	`

	user := &models.User{}
	err := database.DB.QueryRow(query, email, passwordHash, "free").Scan(
		&user.ID, &user.Email, &user.Plan, &user.CreatedAt, &user.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}

	return user, nil
}

func (r *UserRepository) GetByEmail(email string) (*models.User, error) {
	query := `
		SELECT id, email, password_hash, plan, created_at, updated_at
		FROM users
		WHERE email = $1
	`

	user := &models.User{}
	err := database.DB.QueryRow(query, email).Scan(
		&user.ID, &user.Email, &user.Password, &user.Plan,
		&user.CreatedAt, &user.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("user not found")
		}
		return nil, err
	}

	return user, nil
}

func (r *UserRepository) GetByID(id int) (*models.User, error) {
	query := `
		SELECT id, email, password_hash, plan, created_at, updated_at
		FROM users
		WHERE id = $1
	`

	user := &models.User{}
	err := database.DB.QueryRow(query, id).Scan(
		&user.ID, &user.Email, &user.Password, &user.Plan,
		&user.CreatedAt, &user.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("user not found")
		}
		return nil, err
	}

	return user, nil
}

func (r *UserRepository) UpdatePlan(userID int, plan string) error {
	query := `
		UPDATE users
		SET plan = $1, updated_at = CURRENT_TIMESTAMP
		WHERE id = $2
	`

	_, err := database.DB.Exec(query, plan, userID)
	return err
}

