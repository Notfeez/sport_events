package handlers

import (
	"crypto/rand"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"

	"sport-events/internal/db"

	"golang.org/x/crypto/bcrypt"
)

var (
	sessions = make(map[string]int) // sessionID -> userID
	sessMu   sync.RWMutex
)

type AuthRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	FullName string `json:"full_name"`
	Group    string `json:"student_group"`
}

func RegisterUser(w http.ResponseWriter, r *http.Request) {
	var req AuthRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"invalid json"}`, http.StatusBadRequest)
		return
	}

	hash, _ := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)

	var userID int
	err := db.Pool.QueryRow(r.Context(),
		`INSERT INTO users (email, password_hash, full_name, student_group, is_active) 
		 VALUES ($1, $2, $3, $4, TRUE) RETURNING user_id`,
		req.Email, string(hash), req.FullName, req.Group).Scan(&userID)

	if err != nil {
		http.Error(w, `{"error":"email already exists or db error"}`, http.StatusConflict)
		return
	}

	_, _ = db.Pool.Exec(r.Context(), `INSERT INTO user_roles (user_id, role_id) VALUES ($1, 1)`, userID)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{"status": "success", "message": "Вы зарегистрированы"})
}

func LoginUser(w http.ResponseWriter, r *http.Request) {
	var req AuthRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"invalid json"}`, http.StatusBadRequest)
		return
	}

	var userID int
	var hash string
	err := db.Pool.QueryRow(r.Context(),
		`SELECT user_id, password_hash FROM users WHERE email = $1 AND is_active = TRUE`,
		req.Email).Scan(&userID, &hash)

	if err != nil || bcrypt.CompareHashAndPassword([]byte(hash), []byte(req.Password)) != nil {
		http.Error(w, `{"error":"неверный email или пароль"}`, http.StatusUnauthorized)
		return
	}

	// Создаем сессию
	sessionID := generateSessionID()
	sessMu.Lock()
	sessions[sessionID] = userID
	sessMu.Unlock()

	http.SetCookie(w, &http.Cookie{
		Name:     "session_id",
		Value:    sessionID,
		Path:     "/",
		HttpOnly: true,
		MaxAge:   86400,
	})

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "success", "message": "Вход выполнен"})
}

func LogoutUser(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("session_id")
	if err == nil {
		sessMu.Lock()
		delete(sessions, cookie.Value)
		sessMu.Unlock()
	}
	http.SetCookie(w, &http.Cookie{Name: "session_id", Value: "", Path: "/", MaxAge: -1})
	w.WriteHeader(http.StatusOK)
}

func generateSessionID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return fmt.Sprintf("%x", b)
}

func GetUserIDFromSession(r *http.Request) (int, bool) {
	cookie, err := r.Cookie("session_id")
	if err != nil {
		return 0, false
	}
	sessMu.RLock()
	userID, ok := sessions[cookie.Value]
	sessMu.RUnlock()
	return userID, ok
}
