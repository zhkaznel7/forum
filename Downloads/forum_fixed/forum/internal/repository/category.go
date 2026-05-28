package repository

import (
	"database/sql"
	"forum/internal/models"
)

type CategoryRepo struct {
	db *sql.DB
}

func NewCategoryRepo(db *sql.DB) *CategoryRepo {
	return &CategoryRepo{db: db}
}

func (r *CategoryRepo) Create(name string) (*models.Category, error) {
	result, err := r.db.Exec("INSERT INTO categories (name) VALUES (?)", name)
	if err != nil {
		return nil, err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return nil, err
	}
	return r.GetByID(int(id))
}

func (r *CategoryRepo) GetByID(id int) (*models.Category, error) {
	cat := &models.Category{}
	err := r.db.QueryRow("SELECT id, name FROM categories WHERE id = ?", id).Scan(&cat.ID, &cat.Name)
	if err != nil {
		return nil, err
	}
	return cat, nil
}

func (r *CategoryRepo) GetAll() ([]models.Category, error) {
	rows, err := r.db.Query("SELECT id, name FROM categories")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var categories []models.Category
	for rows.Next() {
		var c models.Category
		if err := rows.Scan(&c.ID, &c.Name); err != nil {
			return nil, err
		}
		categories = append(categories, c)
	}
	return categories, rows.Err()
}

func (r *CategoryRepo) Update(id int, name string) (*models.Category, error) {
	_, err := r.db.Exec("UPDATE categories SET name = ? WHERE id = ?", name, id)
	if err != nil {
		return nil, err
	}
	return r.GetByID(id)
}

func (r *CategoryRepo) Delete(id int) error {
	_, err := r.db.Exec("DELETE FROM categories WHERE id = ?", id)
	return err
}
