package repository

import (
	"database/sql"
	"forum/internal/models"
)

type CommentLikeRepo struct {
	db *sql.DB
}

func NewCommentLikeRepo(db *sql.DB) *CommentLikeRepo {
	return &CommentLikeRepo{db: db}
}

func (r *CommentLikeRepo) Create(userID string, commentID int, likeType int) (*models.CommentLike, error) {
	result, err := r.db.Exec(
		"INSERT INTO comment_likes (user_id, comment_id, type) VALUES (?, ?, ?)",
		userID, commentID, likeType,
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

func (r *CommentLikeRepo) GetByID(id int) (*models.CommentLike, error) {
	like := &models.CommentLike{}
	err := r.db.QueryRow(
		"SELECT id, user_id, comment_id, type, created_at FROM comment_likes WHERE id = ?", id,
	).Scan(&like.ID, &like.UserID, &like.CommentID, &like.Type, &like.CreatedAt)
	if err != nil {
		return nil, err
	}
	return like, nil
}

func (r *CommentLikeRepo) CountByComment(commentID int) (int, error) {
	var count int
	err := r.db.QueryRow("SELECT COUNT(*) FROM comment_likes WHERE comment_id = ? AND type = 1", commentID).Scan(&count)
	return count, err
}

func (r *CommentLikeRepo) CountDislikesByComment(commentID int) (int, error) {
	var count int
	err := r.db.QueryRow("SELECT COUNT(*) FROM comment_likes WHERE comment_id = ? AND type = -1", commentID).Scan(&count)
	return count, err
}

// GetReaction returns the user's reaction type: 1 (like), -1 (dislike), or 0 (no reaction).
func (r *CommentLikeRepo) GetReaction(userID string, commentID int) (int, error) {
	var likeType int
	err := r.db.QueryRow(
		"SELECT type FROM comment_likes WHERE user_id = ? AND comment_id = ?", userID, commentID,
	).Scan(&likeType)
	if err == sql.ErrNoRows {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	return likeType, nil
}

// HasLiked kept for backward compatibility.
func (r *CommentLikeRepo) HasLiked(userID string, commentID int) (bool, error) {
	reaction, err := r.GetReaction(userID, commentID)
	return reaction == 1, err
}

func (r *CommentLikeRepo) Delete(userID string, commentID int) error {
	_, err := r.db.Exec("DELETE FROM comment_likes WHERE user_id = ? AND comment_id = ?", userID, commentID)
	return err
}

// React handles like/dislike toggling:
// - Same reaction again → remove it
// - Different reaction → update it
// - No reaction → insert it
func (r *CommentLikeRepo) React(userID string, commentID int, likeType int) error {
	existing, err := r.GetReaction(userID, commentID)
	if err != nil {
		return err
	}

	if existing == 0 {
		_, err = r.Create(userID, commentID, likeType)
		return err
	}

	if existing == likeType {
		return r.Delete(userID, commentID)
	}

	_, err = r.db.Exec(
		"UPDATE comment_likes SET type = ?, created_at = CURRENT_TIMESTAMP WHERE user_id = ? AND comment_id = ?",
		likeType, userID, commentID,
	)
	return err
}

// Toggle kept for backward compatibility.
func (r *CommentLikeRepo) Toggle(userID string, commentID int) error {
	return r.React(userID, commentID, 1)
}
