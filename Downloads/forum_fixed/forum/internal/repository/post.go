package repository

import (
	"database/sql"
	"fmt"
	"strings"

	"forum/internal/models"
)

type PostRepo struct {
	db *sql.DB
}

func NewPostRepo(db *sql.DB) *PostRepo {
	return &PostRepo{db: db}
}

func (r *PostRepo) Create(userID, title, content string, categoryIDs []int) (*models.Post, error) {
	result, err := r.db.Exec(
		"INSERT INTO posts (user_id, title, content) VALUES (?, ?, ?)",
		userID, title, content,
	)
	if err != nil {
		return nil, err
	}

	postID, err := result.LastInsertId()
	if err != nil {
		return nil, err
	}

	for _, catID := range categoryIDs {
		_, err := r.db.Exec(
			"INSERT INTO post_categories (post_id, category_id) VALUES (?, ?)",
			postID, catID,
		)
		if err != nil {
			return nil, err
		}
	}

	return r.GetByID(int(postID))
}

func (r *PostRepo) GetByID(id int) (*models.Post, error) {
	post := &models.Post{}
	err := r.db.QueryRow(
		`SELECT p.id, p.user_id, COALESCE(u.username, 'Unknown'), p.title, p.content, p.created_at 
		 FROM posts p LEFT JOIN users u ON p.user_id = u.id WHERE p.id = ?`, id,
	).Scan(&post.ID, &post.UserID, &post.Username, &post.Title, &post.Content, &post.CreatedAt)
	if err != nil {
		return nil, err
	}

	categories, err := r.getCategoriesForPost(id)
	if err != nil {
		return nil, err
	}
	post.Categories = categories

	return post, nil
}

func (r *PostRepo) GetAll() ([]models.Post, error) {
	rows, err := r.db.Query(`
		SELECT p.id, p.user_id, COALESCE(u.username, 'Unknown'), p.title, p.content, p.created_at 
		FROM posts p LEFT JOIN users u ON p.user_id = u.id 
		ORDER BY p.created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var posts []models.Post
	for rows.Next() {
		var p models.Post
		if err := rows.Scan(&p.ID, &p.UserID, &p.Username, &p.Title, &p.Content, &p.CreatedAt); err != nil {
			return nil, err
		}
		categories, err := r.getCategoriesForPost(p.ID)
		if err != nil {
			return nil, err
		}
		p.Categories = categories
		posts = append(posts, p)
	}
	return posts, rows.Err()
}

func (r *PostRepo) GetByCategory(categoryID int) ([]models.Post, error) {
	rows, err := r.db.Query(`
		SELECT p.id, p.user_id, COALESCE(u.username, 'Unknown'), p.title, p.content, p.created_at 
		FROM posts p
		LEFT JOIN users u ON p.user_id = u.id
		JOIN post_categories pc ON p.id = pc.post_id
		WHERE pc.category_id = ?
		ORDER BY p.created_at DESC`, categoryID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var posts []models.Post
	for rows.Next() {
		var p models.Post
		if err := rows.Scan(&p.ID, &p.UserID, &p.Username, &p.Title, &p.Content, &p.CreatedAt); err != nil {
			return nil, err
		}
		categories, err := r.getCategoriesForPost(p.ID)
		if err != nil {
			return nil, err
		}
		p.Categories = categories
		posts = append(posts, p)
	}
	return posts, rows.Err()
}

func (r *PostRepo) GetByUser(userID string) ([]models.Post, error) {
	rows, err := r.db.Query(`
		SELECT p.id, p.user_id, COALESCE(u.username, 'Unknown'), p.title, p.content, p.created_at 
		FROM posts p LEFT JOIN users u ON p.user_id = u.id 
		WHERE p.user_id = ? ORDER BY p.created_at DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var posts []models.Post
	for rows.Next() {
		var p models.Post
		if err := rows.Scan(&p.ID, &p.UserID, &p.Username, &p.Title, &p.Content, &p.CreatedAt); err != nil {
			return nil, err
		}
		categories, err := r.getCategoriesForPost(p.ID)
		if err != nil {
			return nil, err
		}
		p.Categories = categories
		posts = append(posts, p)
	}
	return posts, rows.Err()
}

func (r *PostRepo) Update(id int, title, content string) (*models.Post, error) {
	_, err := r.db.Exec("UPDATE posts SET title = ?, content = ? WHERE id = ?", title, content, id)
	if err != nil {
		return nil, err
	}
	return r.GetByID(id)
}

func (r *PostRepo) Delete(id int) error {
	_, err := r.db.Exec("DELETE FROM posts WHERE id = ?", id)
	return err
}

func (r *PostRepo) GetByIDs(ids []int) ([]models.Post, error) {
	if len(ids) == 0 {
		return nil, nil
	}

	placeholders := strings.Repeat("?,", len(ids))
	placeholders = placeholders[:len(placeholders)-1]

	args := make([]interface{}, len(ids))
	for i, id := range ids {
		args[i] = id
	}

	rows, err := r.db.Query(fmt.Sprintf(`
		SELECT p.id, p.user_id, COALESCE(u.username, 'Unknown'), p.title, p.content, p.created_at 
		FROM posts p LEFT JOIN users u ON p.user_id = u.id 
		WHERE p.id IN (%s)
		ORDER BY p.created_at DESC`, placeholders), args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var posts []models.Post
	for rows.Next() {
		var p models.Post
		if err := rows.Scan(&p.ID, &p.UserID, &p.Username, &p.Title, &p.Content, &p.CreatedAt); err != nil {
			return nil, err
		}
		categories, _ := r.getCategoriesForPost(p.ID)
		p.Categories = categories
		posts = append(posts, p)
	}
	return posts, rows.Err()
}

func (r *PostRepo) getCategoriesForPost(postID int) ([]models.Category, error) {
	rows, err := r.db.Query(`
		SELECT c.id, c.name FROM categories c
		JOIN post_categories pc ON c.id = pc.category_id
		WHERE pc.post_id = ?`, postID)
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
