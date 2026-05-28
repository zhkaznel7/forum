package handlers

import (
	"encoding/json"
	"fmt"
	"html/template"
	"net/http"
	"strconv"
	"strings"
	"time"

	"forum/internal/models"
	"forum/internal/repository"
)

const (
	MaxTitleLen   = 200
	MaxContentLen = 10000
	MaxCommentLen = 2000
)

type PostHandler struct {
	postRepo        *repository.PostRepo
	commentRepo     *repository.CommentRepo
	postLikeRepo    *repository.PostLikeRepo
	commentLikeRepo *repository.CommentLikeRepo
	categoryRepo    *repository.CategoryRepo
	templates       map[string]*template.Template
}

func NewPostHandler(
	postRepo *repository.PostRepo,
	commentRepo *repository.CommentRepo,
	postLikeRepo *repository.PostLikeRepo,
	commentLikeRepo *repository.CommentLikeRepo,
	categoryRepo *repository.CategoryRepo,
) *PostHandler {
	funcMap := template.FuncMap{
		"formatPostDate": func(t time.Time) string {
			days := int(time.Since(t).Hours() / 24)
			switch {
			case days == 0:
				hours := int(time.Since(t).Hours())
				if hours == 0 {
					return "just now"
				}
				if hours == 1 {
					return "1 hour ago"
				}
				return fmt.Sprintf("%d hours ago", hours)
			case days == 1:
				return fmt.Sprintf("%s (1 day ago)", t.Format("January 2"))
			default:
				return fmt.Sprintf("%s (%d days ago)", t.Format("January 2"), days)
			}
		},
		"isLiked": func(reaction interface{}) bool {
			if r, ok := reaction.(int); ok {
				return r == 1
			}
			return false
		},
		"isDisliked": func(reaction interface{}) bool {
			if r, ok := reaction.(int); ok {
				return r == -1
			}
			return false
		},
	}

	return &PostHandler{
		postRepo:        postRepo,
		commentRepo:     commentRepo,
		postLikeRepo:    postLikeRepo,
		commentLikeRepo: commentLikeRepo,
		categoryRepo:    categoryRepo,
		templates: map[string]*template.Template{
			"home":     template.Must(template.New("home.html").Funcs(funcMap).ParseFiles("templates/home.html")),
			"new_post": template.Must(template.New("new_post.html").Funcs(funcMap).ParseFiles("templates/new_post.html")),
			"post":     template.Must(template.New("post.html").Funcs(funcMap).ParseFiles("templates/post.html")),
		},
	}
}

func (h *PostHandler) HomePage(w http.ResponseWriter, r *http.Request) {
	userID := GetUserID(r)
	filter := r.URL.Query().Get("filter")
	categoryID := r.URL.Query().Get("category")

	var posts []models.Post
	var err error

	switch {
	case categoryID != "":
		catID, _ := strconv.Atoi(categoryID)
		posts, err = h.postRepo.GetByCategory(catID)
	case filter == "my" && userID != "":
		posts, err = h.postRepo.GetByUser(userID)
	case filter == "liked" && userID != "":
		ids, e := h.postLikeRepo.GetPostIDsByUser(userID)
		if e != nil {
			err = e
		} else {
			posts, err = h.postRepo.GetByIDs(ids)
		}
	default:
		posts, err = h.postRepo.GetAll()
	}

	if err != nil {
		RenderError(w, http.StatusInternalServerError, "Internal Server Error", "Failed to load posts.")
		return
	}

	type PostWithCounts struct {
		models.Post
		LikeCount    int
		DislikeCount int
	}

	var postsWithCounts []PostWithCounts
	for _, p := range posts {
		likes, _ := h.postLikeRepo.CountByPost(p.ID)
		dislikes, _ := h.postLikeRepo.CountDislikesByPost(p.ID)
		postsWithCounts = append(postsWithCounts, PostWithCounts{
			Post:         p,
			LikeCount:    likes,
			DislikeCount: dislikes,
		})
	}

	categories, _ := h.categoryRepo.GetAll()

	h.templates["home"].Execute(w, map[string]interface{}{
		"Posts":          postsWithCounts,
		"IsLoggedIn":     userID != "",
		"Username":       GetUsername(r),
		"Categories":     categories,
		"ActiveFilter":   filter,
		"ActiveCategory": categoryID,
	})
}

func (h *PostHandler) NewPostPage(w http.ResponseWriter, r *http.Request) {
	categories, _ := h.categoryRepo.GetAll()

	h.templates["new_post"].Execute(w, map[string]interface{}{
		"Error":      "",
		"Categories": categories,
	})
}

func (h *PostHandler) CreatePost(w http.ResponseWriter, r *http.Request) {
	title := r.FormValue("title")
	content := r.FormValue("content")

	if title == "" || content == "" {
		categories, _ := h.categoryRepo.GetAll()
		h.templates["new_post"].Execute(w, map[string]interface{}{
			"Error":      "Title and content are required",
			"Categories": categories,
		})
		return
	}

	if len(title) > MaxTitleLen {
		categories, _ := h.categoryRepo.GetAll()
		h.templates["new_post"].Execute(w, map[string]interface{}{
			"Error":      fmt.Sprintf("Title is too long (max %d characters)", MaxTitleLen),
			"Categories": categories,
		})
		return
	}

	if len(content) > MaxContentLen {
		categories, _ := h.categoryRepo.GetAll()
		h.templates["new_post"].Execute(w, map[string]interface{}{
			"Error":      fmt.Sprintf("Content is too long (max %d characters)", MaxContentLen),
			"Categories": categories,
		})
		return
	}

	// Parse selected category IDs
	var categoryIDs []int
	for _, v := range r.Form["categories"] {
		id, err := strconv.Atoi(v)
		if err == nil {
			categoryIDs = append(categoryIDs, id)
		}
	}

	// TODO: get user ID from session
	userID := GetUserID(r)

	_, err := h.postRepo.Create(userID, title, content, categoryIDs)
	if err != nil {
		categories, _ := h.categoryRepo.GetAll()
		h.templates["new_post"].Execute(w, map[string]interface{}{
			"Error":      "Failed to create post",
			"Categories": categories,
		})
		return
	}

	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (h *PostHandler) ViewPost(w http.ResponseWriter, r *http.Request) {
	// Extract post ID from URL path: /post/{id}
	parts := strings.Split(r.URL.Path, "/")
	if len(parts) < 3 {
		RenderError(w, http.StatusNotFound, "Page Not Found", "The page you're looking for doesn't exist.")
		return
	}

	postID, err := strconv.Atoi(parts[2])
	if err != nil {
		RenderError(w, http.StatusNotFound, "Page Not Found", "Invalid post ID.")
		return
	}

	post, err := h.postRepo.GetByID(postID)
	if err != nil {
		RenderError(w, http.StatusNotFound, "Post Not Found", "This post doesn't exist or has been removed.")
		return
	}

	comments, _ := h.commentRepo.GetByPost(postID)
	likeCount, _ := h.postLikeRepo.CountByPost(postID)
	dislikeCount, _ := h.postLikeRepo.CountDislikesByPost(postID)

	userID := GetUserID(r)
	var reaction int
	if userID != "" {
		reaction, _ = h.postLikeRepo.GetReaction(userID, postID)
	}

	type CommentWithLikes struct {
		ID           int
		UserID       string
		Username     string
		PostID       int
		Content      string
		CreatedAt    time.Time
		LikeCount    int
		DislikeCount int
		Reaction     int
	}

	var commentsWithLikes []CommentWithLikes
	for _, c := range comments {
		count, _ := h.commentLikeRepo.CountByComment(c.ID)
		dislikes, _ := h.commentLikeRepo.CountDislikesByComment(c.ID)
		var cReaction int
		if userID != "" {
			cReaction, _ = h.commentLikeRepo.GetReaction(userID, c.ID)
		}
		commentsWithLikes = append(commentsWithLikes, CommentWithLikes{
			ID:           c.ID,
			UserID:       c.UserID,
			Username:     c.Username,
			PostID:       c.PostID,
			Content:      c.Content,
			CreatedAt:    c.CreatedAt,
			LikeCount:    count,
			DislikeCount: dislikes,
			Reaction:     cReaction,
		})
	}

	h.templates["post"].Execute(w, map[string]interface{}{
		"Post":         post,
		"Comments":     commentsWithLikes,
		"LikeCount":    likeCount,
		"DislikeCount": dislikeCount,
		"Reaction":     reaction,
		"IsLoggedIn":   userID != "",
		"IsOwner":      userID == post.UserID,
		"Username":     GetUsername(r),
	})
}

func (h *PostHandler) AddComment(w http.ResponseWriter, r *http.Request) {
	// Extract post ID from URL path: /post/{id}/comment
	parts := strings.Split(r.URL.Path, "/")
	if len(parts) < 4 {
		RenderError(w, http.StatusNotFound, "Page Not Found", "The page you're looking for doesn't exist.")
		return
	}

	postID, err := strconv.Atoi(parts[2])
	if err != nil {
		RenderError(w, http.StatusNotFound, "Page Not Found", "Invalid post ID.")
		return
	}

	content := r.FormValue("content")
	if content == "" {
		http.Redirect(w, r, "/post/"+parts[2], http.StatusSeeOther)
		return
	}

	if len(content) > MaxCommentLen {
		RenderError(w, http.StatusBadRequest, "Comment Too Long",
			fmt.Sprintf("Comment must be under %d characters.", MaxCommentLen))
		return
	}

	// Get user ID from session
	userID := GetUserID(r)

	h.commentRepo.Create(userID, postID, content)

	http.Redirect(w, r, "/post/"+parts[2], http.StatusSeeOther)
}

func (h *PostHandler) CreateCategory(w http.ResponseWriter, r *http.Request) {
	name := r.FormValue("name")
	if name != "" {
		h.categoryRepo.Create(name)
	}
	http.Redirect(w, r, "/new-post", http.StatusSeeOther)
}

func (h *PostHandler) LikePost(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(r.URL.Path, "/")
	if len(parts) < 3 {
		RenderError(w, http.StatusNotFound, "Page Not Found", "The page you're looking for doesn't exist.")
		return
	}

	postID, err := strconv.Atoi(parts[2])
	if err != nil {
		RenderError(w, http.StatusBadRequest, "Bad Request", "Invalid post ID.")
		return
	}

	userID := GetUserID(r)
	h.postLikeRepo.React(userID, postID, 1)

	// AJAX request — JSON response
	if r.Header.Get("X-Requested-With") == "XMLHttpRequest" {
		likes, _ := h.postLikeRepo.CountByPost(postID)
		dislikes, _ := h.postLikeRepo.CountDislikesByPost(postID)
		reaction, _ := h.postLikeRepo.GetReaction(userID, postID)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"likes":    likes,
			"dislikes": dislikes,
			"reaction": reaction,
		})
		return
	}

	http.Redirect(w, r, "/post/"+parts[2], http.StatusSeeOther)
}

func (h *PostHandler) DislikePost(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(r.URL.Path, "/")
	if len(parts) < 3 {
		RenderError(w, http.StatusNotFound, "Page Not Found", "The page you're looking for doesn't exist.")
		return
	}

	postID, err := strconv.Atoi(parts[2])
	if err != nil {
		RenderError(w, http.StatusBadRequest, "Bad Request", "Invalid post ID.")
		return
	}

	userID := GetUserID(r)
	h.postLikeRepo.React(userID, postID, -1)

	// AJAX request — JSON response
	if r.Header.Get("X-Requested-With") == "XMLHttpRequest" {
		likes, _ := h.postLikeRepo.CountByPost(postID)
		dislikes, _ := h.postLikeRepo.CountDislikesByPost(postID)
		reaction, _ := h.postLikeRepo.GetReaction(userID, postID)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"likes":    likes,
			"dislikes": dislikes,
			"reaction": reaction,
		})
		return
	}

	http.Redirect(w, r, "/post/"+parts[2], http.StatusSeeOther)
}

func (h *PostHandler) LikeComment(w http.ResponseWriter, r *http.Request) {
	// URL: /comment/{id}/like
	parts := strings.Split(r.URL.Path, "/")
	if len(parts) < 3 {
		RenderError(w, http.StatusNotFound, "Page Not Found", "The page you're looking for doesn't exist.")
		return
	}

	commentID, err := strconv.Atoi(parts[2])
	if err != nil {
		RenderError(w, http.StatusNotFound, "Page Not Found", "Invalid comment ID.")
		return
	}

	userID := GetUserID(r)
	h.commentLikeRepo.React(userID, commentID, 1)

	// Redirect back to the post page
	comment, err := h.commentRepo.GetByID(commentID)
	if err != nil {
		RenderError(w, http.StatusInternalServerError, "Internal Server Error", "Could not find the associated post.")
		return
	}
	http.Redirect(w, r, fmt.Sprintf("/post/%d", comment.PostID), http.StatusSeeOther)
}

func (h *PostHandler) DislikeComment(w http.ResponseWriter, r *http.Request) {
	// URL: /comment/{id}/dislike
	parts := strings.Split(r.URL.Path, "/")
	if len(parts) < 3 {
		RenderError(w, http.StatusNotFound, "Page Not Found", "The page you're looking for doesn't exist.")
		return
	}

	commentID, err := strconv.Atoi(parts[2])
	if err != nil {
		RenderError(w, http.StatusNotFound, "Page Not Found", "Invalid comment ID.")
		return
	}

	userID := GetUserID(r)
	h.commentLikeRepo.React(userID, commentID, -1)

	comment, err := h.commentRepo.GetByID(commentID)
	if err != nil {
		RenderError(w, http.StatusInternalServerError, "Internal Server Error", "Could not find the associated post.")
		return
	}
	http.Redirect(w, r, fmt.Sprintf("/post/%d", comment.PostID), http.StatusSeeOther)
}

func (h *PostHandler) DeletePost(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(r.URL.Path, "/")
	if len(parts) < 3 {
		RenderError(w, http.StatusNotFound, "Page Not Found", "The page you're looking for doesn't exist.")
		return
	}

	postID, err := strconv.Atoi(parts[2])
	if err != nil {
		RenderError(w, http.StatusNotFound, "Page Not Found", "Invalid post ID.")
		return
	}

	post, err := h.postRepo.GetByID(postID)
	if err != nil {
		RenderError(w, http.StatusNotFound, "Post Not Found", "This post doesn't exist or has been removed.")
		return
	}

	userID := GetUserID(r)
	if userID != post.UserID {
		RenderError(w, http.StatusForbidden, "Forbidden", "You don't have permission to delete this post.")
		return
	}

	h.postRepo.Delete(postID)
	http.Redirect(w, r, "/", http.StatusSeeOther)
}
