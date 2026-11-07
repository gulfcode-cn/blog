package main

import (
	"errors"
	"log"
	"net/http"
)

func (app *application) requireAdmin(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie("admin_session")
		if errors.Is(err, http.ErrNoCookie) {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
			return
		}
		if authorized, err := app.validateAdminSession(cookie.Value); err != nil {
			log.Printf("validate admin session: %v", err)
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal_error"})
			return
		} else if authorized {
			next(w, r)
			return
		} else {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
		}
	}
}
