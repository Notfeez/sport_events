package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"sport-events/internal/db"

	"github.com/go-chi/chi/v5"
)

func Health(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

type Activity struct {
	ID       int    `json:"id"`
	Title    string `json:"title"`
	Type     string `json:"type"`
	StartsAt string `json:"starts_at"`
	Location string `json:"location"`
	Capacity *int   `json:"capacity,omitempty"`
}

func ListEvents(w http.ResponseWriter, r *http.Request) {
	query := `
		SELECT activity_id, title, activity_type, starts_at, COALESCE(location, ''), capacity
		FROM activities
		WHERE is_published = TRUE
		ORDER BY starts_at ASC
	`
	rows, err := db.Pool.Query(r.Context(), query)
	if err != nil {
		http.Error(w, `{"error":"db error"}`, http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var activities []Activity
	for rows.Next() {
		var a Activity
		var startsAt time.Time
		if err := rows.Scan(&a.ID, &a.Title, &a.Type, &startsAt, &a.Location, &a.Capacity); err != nil {
			continue
		}
		a.StartsAt = startsAt.Format(time.RFC3339)
		activities = append(activities, a)
	}
	if activities == nil {
		activities = []Activity{}
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(activities)
}

// RegisterForEvent — запись студента на событие
func RegisterForEvent(w http.ResponseWriter, r *http.Request) {
	// 1. Получаем ID события из URL
	eventIDStr := chi.URLParam(r, "id")
	eventID, err := strconv.Atoi(eventIDStr)
	if err != nil {
		http.Error(w, `{"error":"invalid event id"}`, http.StatusBadRequest)
		return
	}

	studentID, ok := GetUserIDFromSession(r)
	if !ok {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]string{"error": "Вы не авторизованы"})
		return
	}

	// 2. Пытаемся сделать INSERT в базу
	query := `
		INSERT INTO registrations (activity_id, student_id, status)
		VALUES ($1, $2, 'registered')
	`
	_, err = db.Pool.Exec(r.Context(), query, eventID, studentID)

	if err != nil {
		// Обработка ошибок БД
		errMsg := err.Error()

		// Ошибка уникальности (уже записан)
		if strings.Contains(errMsg, "unique constraint") {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusConflict)
			json.NewEncoder(w).Encode(map[string]string{"error": "Вы уже записаны на это мероприятие"})
			return
		}

		if strings.Contains(errMsg, "Activity capacity is full") {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusConflict)
			json.NewEncoder(w).Encode(map[string]string{"error": "Мест больше нет"})
			return
		}

		// Прочие ошибки
		http.Error(w, `{"error":"failed to register"}`, http.StatusInternalServerError)
		return
	}

	// 3. Если всё ок — возвращаем успех
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{"status": "success", "message": "Вы успешно записались!"})
}

// MyRegistrations — получить список событий, на которые записан текущий студент
func MyRegistrations(w http.ResponseWriter, r *http.Request) {
	studentID, ok := GetUserIDFromSession(r)
	if !ok {
		http.Error(w, `{"error":"Вы не авторизованы"}`, http.StatusUnauthorized)
		return
	}

	query := `
		SELECT a.activity_id, a.title, a.starts_at, a.location, r.status, r.registration_id
		FROM registrations r
		JOIN activities a ON a.activity_id = r.activity_id
		WHERE r.student_id = $1 AND r.status = 'registered'
		ORDER BY a.starts_at ASC
	`
	rows, err := db.Pool.Query(r.Context(), query, studentID)
	if err != nil {
		http.Error(w, `{"error":"db error"}`, http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var res []map[string]interface{}
	for rows.Next() {
		var id, regID int
		var title, loc, status string
		var startsAt time.Time
		rows.Scan(&id, &title, &startsAt, &loc, &status, &regID)
		res = append(res, map[string]interface{}{
			"activity_id":     id,
			"registration_id": regID,
			"title":           title,
			"starts_at":       startsAt.Format(time.RFC3339),
			"location":        loc,
			"status":          status,
		})
	}
	if res == nil {
		res = []map[string]interface{}{}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(res)
}

// CancelRegistration — отменить запись
func CancelRegistration(w http.ResponseWriter, r *http.Request) {
	studentID, ok := GetUserIDFromSession(r)
	if !ok {
		http.Error(w, `{"error":"Вы не авторизованы"}`, http.StatusUnauthorized)
		return
	}

	regIDStr := chi.URLParam(r, "id")
	regID, err := strconv.Atoi(regIDStr)
	if err != nil {
		http.Error(w, `{"error":"invalid id"}`, http.StatusBadRequest)
		return
	}

	// Меняем статус на 'cancelled' (место освобождается)
	_, err = db.Pool.Exec(r.Context(),
		`UPDATE registrations SET status = 'cancelled', cancelled_at = NOW() 
		 WHERE registration_id = $1 AND student_id = $2 AND status = 'registered'`,
		regID, studentID)

	if err != nil {
		http.Error(w, `{"error":"failed to cancel"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "success", "message": "Запись отменена"})
}
