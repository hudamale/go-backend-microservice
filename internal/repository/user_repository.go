package repository

import (
	"database/sql"
	"go-backend-microservice/internal/domain"
)

type UserRepository struct {
	DB *sql.DB
}

func (r *UserRepository) GetAll() ([]domain.User, error) {

	rows, err := r.DB.Query("SELECT id, name, email FROM users")
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var users []domain.User

	for rows.Next() {

		var u domain.User

		rows.Scan(&u.ID, &u.Name, &u.Email)

		users = append(users, u)
	}

	return users, nil
}

func (r *UserRepository) GetByID(id int64) (*domain.User, error) {

	row := r.DB.QueryRow("SELECT id, name, email FROM users WHERE id = ?", id)

	var u domain.User

	err := row.Scan(&u.ID, &u.Name, &u.Email)
	if err != nil {
		return nil, err
	}

	return &u, nil
}

func (r *UserRepository) Create(u *domain.User) error {

	result, err := r.DB.Exec(
		"INSERT INTO users (name, email) VALUES (?, ?)",
		u.Name,
		u.Email,
	)

	if err != nil {
		return err
	}

	id, _ := result.LastInsertId()
	u.ID = id

	return nil
}

func (r *UserRepository) Update(id int64, u *domain.User) error {

	_, err := r.DB.Exec(
		"UPDATE users SET name=?, email=? WHERE id=?",
		u.Name,
		u.Email,
		id,
	)

	return err
}

func (r *UserRepository) Delete(id int64) error {

	_, err := r.DB.Exec("DELETE FROM users WHERE id=?", id)

	return err
}
