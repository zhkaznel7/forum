package repository

import (
	"database/sql"
	"forum/internal/models"
)

type CommentRepo struct {
	db *sql.DB
}

func NewCommentRepo(db *sql.DB) *CommentRepo {
	return &CommentRepo{db: db}
}

func (r *CommentRepo) Create(userID string, postID int, content string) (*models.Comment, error) {
	result, err := r.db.Exec(
		"INSERT INTO comments (user_id, post_id, content) VALUES (?, ?, ?)",
		userID, postID, content,
	)
	if err != nil {
		return nil, err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return nil, err
	}
	return r.GetByID(int(id))
}

func (r *CommentRepo) GetByID(id int) (*models.Comment, error) {
	comment := &models.Comment{}
	err := r.db.QueryRow(
		"SELECT id, user_id, post_id, content, created_at FROM comments WHERE id = ?", id,
	).Scan(&comment.ID, &comment.UserID, &comment.PostID, &comment.Content, &comment.CreatedAt)
	if err != nil {
		return nil, err
	}
	return comment, nil
}

func (r *CommentRepo) GetByPost(postID int) ([]models.Comment, error) {
	rows, err := r.db.Query(
		"SELECT c.id, c.user_id, u.username, c.post_id, c.content, c.created_at FROM comments c JOIN users u ON c.user_id = u.id WHERE c.post_id = ? ORDER BY c.created_at ASC", postID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var comments []models.Comment
	for rows.Next() {
		var c models.Comment
		if err := rows.Scan(&c.ID, &c.UserID, &c.Username, &c.PostID, &c.Content, &c.CreatedAt); err != nil {
			return nil, err
		}
		comments = append(comments, c)
	}
	return comments, rows.Err()
}

func (r *CommentRepo) GetByUser(userID string) ([]models.Comment, error) {
	rows, err := r.db.Query(
		"SELECT id, user_id, post_id, content, created_at FROM comments WHERE user_id = ? ORDER BY created_at DESC", userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var comments []models.Comment
	for rows.Next() {
		var c models.Comment
		if err := rows.Scan(&c.ID, &c.UserID, &c.PostID, &c.Content, &c.CreatedAt); err != nil {
			return nil, err
		}
		comments = append(comments, c)
	}
	return comments, rows.Err()
}

func (r *CommentRepo) Update(id int, content string) (*models.Comment, error) {
	_, err := r.db.Exec("UPDATE comments SET content = ? WHERE id = ?", content, id)
	if err != nil {
		return nil, err
	}
	return r.GetByID(id)
}

func (r *CommentRepo) Delete(id int) error {
	_, err := r.db.Exec("DELETE FROM comments WHERE id = ?", id)
	return err
}
