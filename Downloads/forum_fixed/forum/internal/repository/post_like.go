package repository

import (
	"database/sql"
	"forum/internal/models"
)

type PostLikeRepo struct {
	db *sql.DB
}

func NewPostLikeRepo(db *sql.DB) *PostLikeRepo {
	return &PostLikeRepo{db: db}
}

func (r *PostLikeRepo) Create(userID string, postID int, likeType int) (*models.PostLike, error) {
	result, err := r.db.Exec(
		"INSERT INTO post_likes (user_id, post_id, type) VALUES (?, ?, ?)",
		userID, postID, likeType,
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

func (r *PostLikeRepo) GetByID(id int) (*models.PostLike, error) {
	like := &models.PostLike{}
	err := r.db.QueryRow(
		"SELECT id, user_id, post_id, type, created_at FROM post_likes WHERE id = ?", id,
	).Scan(&like.ID, &like.UserID, &like.PostID, &like.Type, &like.CreatedAt)
	if err != nil {
		return nil, err
	}
	return like, nil
}

func (r *PostLikeRepo) CountByPost(postID int) (int, error) {
	var count int
	err := r.db.QueryRow("SELECT COUNT(*) FROM post_likes WHERE post_id = ? AND type = 1", postID).Scan(&count)
	return count, err
}

func (r *PostLikeRepo) CountDislikesByPost(postID int) (int, error) {
	var count int
	err := r.db.QueryRow("SELECT COUNT(*) FROM post_likes WHERE post_id = ? AND type = -1", postID).Scan(&count)
	return count, err
}

// GetReaction returns the user's reaction type: 1 (like), -1 (dislike), or 0 (no reaction).
func (r *PostLikeRepo) GetReaction(userID string, postID int) (int, error) {
	var likeType int
	err := r.db.QueryRow(
		"SELECT type FROM post_likes WHERE user_id = ? AND post_id = ?", userID, postID,
	).Scan(&likeType)
	if err == sql.ErrNoRows {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	return likeType, nil
}

// HasLiked kept for backward compatibility (used by "Liked" filter).
func (r *PostLikeRepo) HasLiked(userID string, postID int) (bool, error) {
	reaction, err := r.GetReaction(userID, postID)
	return reaction == 1, err
}

func (r *PostLikeRepo) Delete(userID string, postID int) error {
	_, err := r.db.Exec("DELETE FROM post_likes WHERE user_id = ? AND post_id = ?", userID, postID)
	return err
}

// React handles like/dislike toggling:
// - Same reaction again → remove it
// - Different reaction → update it
// - No reaction → insert it
func (r *PostLikeRepo) React(userID string, postID int, likeType int) error {
	existing, err := r.GetReaction(userID, postID)
	if err != nil {
		return err
	}

	if existing == 0 {
		// No existing reaction, insert new one
		_, err = r.Create(userID, postID, likeType)
		return err
	}

	if existing == likeType {
		// Same reaction, remove it (toggle off)
		return r.Delete(userID, postID)
	}

	// Different reaction, update it
	_, err = r.db.Exec(
		"UPDATE post_likes SET type = ?, created_at = CURRENT_TIMESTAMP WHERE user_id = ? AND post_id = ?",
		likeType, userID, postID,
	)
	return err
}

// Toggle kept for backward compatibility.
func (r *PostLikeRepo) Toggle(userID string, postID int) error {
	return r.React(userID, postID, 1)
}

func (r *PostLikeRepo) GetPostIDsByUser(userID string) ([]int, error) {
	rows, err := r.db.Query("SELECT post_id FROM post_likes WHERE user_id = ? AND type = 1", userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var ids []int
	for rows.Next() {
		var id int
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}
