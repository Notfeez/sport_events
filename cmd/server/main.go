package main

import (
	"log"
	"net/http"
	"os"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/joho/godotenv"

	"sport-events/internal/handlers"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println(".env не найден, используем переменные окружения")
	}

	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	fs := http.FileServer(http.Dir("./static"))
	r.Handle("/static/*", http.StripPrefix("/static/", fs))
	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "./static/index.html")
	})

	r.Get("/api/health", handlers.Health)
	r.Get("/api/events", handlers.ListEvents)
	r.Post("/api/events/{id}/register", handlers.RegisterForEvent)
	r.Post("/api/auth/register", handlers.RegisterUser)
	r.Post("/api/auth/login", handlers.LoginUser)
	r.Post("/api/auth/logout", handlers.LogoutUser)
	r.Get("/api/my-registrations", handlers.MyRegistrations)
	r.Delete("/api/registrations/{id}", handlers.CancelRegistration)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	log.Printf("Сервер на http://localhost:%s", port)
	log.Fatal(http.ListenAndServe(":"+port, r))
}
