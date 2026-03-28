package repositories

import (
	"mobile-library/internal/models"
)

type UserRepository struct {
	db *DB
}

func NewUserRepository(db *DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) Create(user *models.User) error {
	return r.db.conn.QueryRow(
		`INSERT INTO users (name, email, phone, password, created_at) 
		 VALUES ($1, $2, $3, $4, NOW()) RETURNING id, created_at`,
		user.Name, user.Email, user.Phone, user.Password,
	).Scan(&user.ID, &user.CreatedAt)
}

func (r *UserRepository) FindByEmail(email string) (*models.User, error) {
	user := &models.User{}
	err := r.db.conn.QueryRow(
		`SELECT id, name, email, phone, password, created_at FROM users WHERE email = $1`,
		email,
	).Scan(&user.ID, &user.Name, &user.Email, &user.Phone, &user.Password, &user.CreatedAt)

	if err != nil {
		return nil, err
	}
	return user, nil
}

func (r *UserRepository) FindByID(id uint) (*models.User, error) {
	user := &models.User{}
	err := r.db.conn.QueryRow(
		`SELECT id, name, email, phone, password, created_at FROM users WHERE id = $1`,
		id,
	).Scan(&user.ID, &user.Name, &user.Email, &user.Phone, &user.Password, &user.CreatedAt)

	if err != nil {
		return nil, err
	}
	return user, nil
}

func (r *UserRepository) Update(user *models.User) error {
	_, err := r.db.conn.Exec(
		`UPDATE users SET name = $1, phone = $2 WHERE id = $3`,
		user.Name, user.Phone, user.ID,
	)
	return err
}

func (r *UserRepository) UpdatePassword(id uint, hash string) error {
	_, err := r.db.conn.Exec(
		`UPDATE users SET password = $1 WHERE id = $2`,
		hash, id,
	)
	return err
}
