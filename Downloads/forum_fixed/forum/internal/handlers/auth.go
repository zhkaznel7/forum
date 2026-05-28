package handlers

import (
	"html/template"
	"net/http"
	"time"

	"forum/internal/repository"

	"golang.org/x/crypto/bcrypt"
)

const sessionDuration = 24 * time.Hour

type AuthHandler struct {
	userRepo    *repository.UserRepo
	sessionRepo *repository.SessionRepo
	templates   map[string]*template.Template
}

func NewAuthHandler(userRepo *repository.UserRepo, sessionRepo *repository.SessionRepo) *AuthHandler {
	return &AuthHandler{
		userRepo:    userRepo,
		sessionRepo: sessionRepo,
		templates: map[string]*template.Template{
			"login":    template.Must(template.ParseFiles("templates/login.html")),
			"register": template.Must(template.ParseFiles("templates/register.html")),
		},
	}
}

func (h *AuthHandler) LoginPage(w http.ResponseWriter, r *http.Request) {
	h.templates["login"].Execute(w, map[string]interface{}{
		"Error": "",
	})
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	email := r.FormValue("email")
	password := r.FormValue("password")

	user, err := h.userRepo.GetByEmail(email)
	if err != nil {
		h.templates["login"].Execute(w, map[string]interface{}{
			"Error": "Invalid email or password",
		})
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		h.templates["login"].Execute(w, map[string]interface{}{
			"Error": "Invalid email or password",
		})
		return
	}

	// Delete any existing sessions for this user (single session policy)
	h.sessionRepo.DeleteByUser(user.ID)

	session, err := h.sessionRepo.Create(user.ID, sessionDuration)
	if err != nil {
		h.templates["login"].Execute(w, map[string]interface{}{
			"Error": "Something went wrong, please try again",
		})
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "session_token",
		Value:    session.ID,
		Path:     "/",
		Expires:  session.ExpiresAt,
		HttpOnly: true,
	})

	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (h *AuthHandler) RegisterPage(w http.ResponseWriter, r *http.Request) {
	h.templates["register"].Execute(w, map[string]interface{}{
		"Error": "",
	})
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	username := r.FormValue("username")
	email := r.FormValue("email")
	password := r.FormValue("password")
	confirmPassword := r.FormValue("confirm_password")

	if username == "" || email == "" || password == "" {
		h.renderRegisterError(w, "All fields are required")
		return
	}

	if len(password) < 6 {
		h.renderRegisterError(w, "Password must be at least 6 characters")
		return
	}

	if password != confirmPassword {
		h.renderRegisterError(w, "Passwords do not match")
		return
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		h.renderRegisterError(w, "Something went wrong, please try again")
		return
	}

	_, err = h.userRepo.Create(username, email, string(hashedPassword))
	if err != nil {
		h.renderRegisterError(w, "Email or username already taken")
		return
	}

	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("session_token")
	if err == nil {
		h.sessionRepo.Delete(cookie.Value)
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "session_token",
		Value:    "",
		Path:     "/",
		Expires:  time.Unix(0, 0),
		HttpOnly: true,
	})

	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

func (h *AuthHandler) renderRegisterError(w http.ResponseWriter, errMsg string) {
	h.templates["register"].Execute(w, map[string]interface{}{
		"Error": errMsg,
	})
}
