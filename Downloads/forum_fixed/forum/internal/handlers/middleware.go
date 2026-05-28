package handlers

import (
	"context"
	"html/template"
	"log"
	"net/http"

	"forum/internal/repository"
)

type contextKey string

const UserIDKey contextKey = "userID"
const UsernameKey contextKey = "username"

func GetUserID(r *http.Request) string {
	if id, ok := r.Context().Value(UserIDKey).(string); ok {
		return id
	}
	return ""
}

func GetUsername(r *http.Request) string {
	if name, ok := r.Context().Value(UsernameKey).(string); ok {
		return name
	}
	return ""
}

// AuthMiddleware checks for a valid session cookie and injects user ID and username into context.
func AuthMiddleware(sessionRepo *repository.SessionRepo, userRepo *repository.UserRepo, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie("session_token")
		if err == nil && cookie.Value != "" { // MEANS cookie exists!
			session, err := sessionRepo.GetByToken(cookie.Value)  // Get user_id from from cookie token
			if err == nil {
				// context.WithValue(parent, key, value) -> creates new contexts by adding key value pair to the parent context
				ctx := context.WithValue(r.Context(), UserIDKey, session.UserID)
				user, err := userRepo.GetByID(session.UserID)
				if err == nil {
					ctx = context.WithValue(ctx, UsernameKey, user.Username)
				}
				// creates new request with updated context
				r = r.WithContext(ctx)
			}
		}
		next.ServeHTTP(w, r)
	})
}

// RequireAuth redirects to /login if the user is not authenticated.
func RequireAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if GetUserID(r) == "" {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		next(w, r)
	}
}

// errorData holds the data passed to the error template.
type errorData struct {
	Code    int
	Title   string
	Message string
}

// RenderError renders the error.html template with the given status code and message.
func RenderError(w http.ResponseWriter, code int, title, message string) {
	w.WriteHeader(code)
	tmpl, err := template.ParseFiles("templates/error.html")
	if err != nil {
		log.Printf("Error parsing error template: %v", err)
		http.Error(w, message, code)
		return
	}
	data := errorData{
		Code:    code,
		Title:   title,
		Message: message,
	}
	if err := tmpl.Execute(w, data); err != nil {
		log.Printf("Error executing error template: %v", err)
	}
}

// statusCapture wraps http.ResponseWriter to capture the status code.
type statusCapture struct {
	http.ResponseWriter
	code        int
	written     bool
}

func (sc *statusCapture) WriteHeader(code int) {
	if !sc.written {
		sc.code = code
		sc.written = true
	}
	sc.ResponseWriter.WriteHeader(code)
}

func (sc *statusCapture) Write(b []byte) (int, error) {
	if !sc.written {
		sc.code = http.StatusOK
		sc.written = true
	}
	return sc.ResponseWriter.Write(b)
}

// ErrorMiddleware catches 404 responses from the default mux (unmatched routes)
// and renders a custom error page. For 500 errors, use RenderError directly in handlers.
func ErrorMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sc := &statusCapture{ResponseWriter: w}
		next.ServeHTTP(sc, r)

		// If nothing was written and no route matched, Go's ServeMux returns 404 by default.
		// We handle this by checking if the mux wrote a 404.
		// Note: Go 1.22+ ServeMux handles unmatched routes internally,
		// so we use a NotFound handler approach instead (see main.go).
	})
}
