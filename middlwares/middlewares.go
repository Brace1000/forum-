package middlewares

import (
	"net/http"
)

// AuthMiddleware ensures the user is authenticated.
func AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie("session_token")
		if err != nil || cookie.Value == "" {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}
		// Continue with the next handler
		next.ServeHTTP(w, r)
	})
}
