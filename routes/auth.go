// routes/auth.go
package routes

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type User struct {
    ID       int
    Email    string
    Username string
    Password string
}

func RegisterHandler(db *sql.DB) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        if r.Method != http.MethodPost {
            http.Error(w, "Invalid request method", http.StatusMethodNotAllowed)
            return
        }

        email := r.FormValue("email")
        username := r.FormValue("username")
        password := r.FormValue("password")

        if email == "" || username == "" || password == "" {
            http.Error(w, "All fields are required", http.StatusBadRequest)
            return
        }

        // Hash password
        hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
        if err != nil {
            http.Error(w, "Server error", http.StatusInternalServerError)
            return
        }

        // Insert user with hashed password
        _, err = db.Exec(
            "INSERT INTO users (email, username, password) VALUES (?, ?, ?)",
            email, username, string(hashedPassword),
        )
        if err != nil {
            http.Error(w, "Email or username already exists", http.StatusConflict)
            return
        }

        w.WriteHeader(http.StatusCreated)
        fmt.Fprintln(w, "User registered successfully")
    }
}

func LoginHandler(db *sql.DB) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        if r.Method != http.MethodPost {
            http.Error(w, "Invalid request method", http.StatusMethodNotAllowed)
            return
        }

        email := r.FormValue("email")
        password := r.FormValue("password")

        if email == "" || password == "" {
            http.Error(w, "All fields are required", http.StatusBadRequest)
            return
        }

        var user User
        err := db.QueryRow(
            "SELECT id, email, username, password FROM users WHERE email = ?",
            email,
        ).Scan(&user.ID, &user.Email, &user.Username, &user.Password)

        if err != nil {
            http.Error(w, "Invalid credentials", http.StatusUnauthorized)
            return
        }

        // Check password
        err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password))
        if err != nil {
            http.Error(w, "Invalid credentials", http.StatusUnauthorized)
            return
        }

        // Create session
        sessionID := uuid.New().String()
        expiresAt := time.Now().Add(24 * time.Hour)

        _, err = db.Exec(
            "INSERT INTO sessions (id, user_id, expires_at) VALUES (?, ?, ?)",
            sessionID, user.ID, expiresAt,
        )
        if err != nil {
            http.Error(w, "Server error", http.StatusInternalServerError)
            return
        }

        // Set session cookie
        http.SetCookie(w, &http.Cookie{
            Name:     "session",
            Value:    sessionID,
            Expires:  expiresAt,
            HttpOnly: true,
            Path:     "/",
        })

        w.WriteHeader(http.StatusOK)
        fmt.Fprintln(w, "Login successful")
    }
}

func LogoutHandler(db *sql.DB) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        cookie, err := r.Cookie("session")
        if err == nil {
            // Delete session from database
            _, _ = db.Exec("DELETE FROM sessions WHERE id = ?", cookie.Value)
        }

        // Clear cookie
        http.SetCookie(w, &http.Cookie{
            Name:     "session",
            Value:    "",
            Expires:  time.Now().Add(-time.Hour),
            HttpOnly: true,
            Path:     "/",
        })

        http.Redirect(w, r, "/", http.StatusSeeOther)
    }
}

// Middleware to check if user is authenticated
func AuthMiddleware(db *sql.DB, next http.HandlerFunc) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        cookie, err := r.Cookie("session")
        if err != nil {
            http.Error(w, "Unauthorized", http.StatusUnauthorized)
            return
        }

        var userID int
        var expiresAt time.Time
        err = db.QueryRow(
            "SELECT user_id, expires_at FROM sessions WHERE id = ?",
            cookie.Value,
        ).Scan(&userID, &expiresAt)

        if err != nil || time.Now().After(expiresAt) {
            http.Error(w, "Unauthorized", http.StatusUnauthorized)
            return
        }

        // Add user ID to request context
        ctx := r.Context()
        r = r.WithContext(context.WithValue(ctx, "userID", userID))

        next(w, r)
    }
}