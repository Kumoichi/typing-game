package api

import (
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"os"

	"github.com/Kumoichi/typing-game/backend/internal/application"
	"github.com/Kumoichi/typing-game/backend/internal/db"
	"github.com/Kumoichi/typing-game/backend/internal/handler"
	"github.com/Kumoichi/typing-game/backend/internal/infrastructure/persistence"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
)

func Serve(migrations fs.FS) {
	dsn := buildDSN()

	database, err := db.New(dsn, migrations)
	if err != nil {
		log.Fatal(err)
	}
	defer database.Close()

	scoreRepo := persistence.NewScoreRepository(database.DB)
	scoreUseCase := application.NewScoreUseCase(scoreRepo)
	h := handler.New(scoreUseCase)

	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins: []string{"http://localhost:3000"},
		AllowedMethods: []string{"GET", "POST"},
		AllowedHeaders: []string{"Content-Type"},
	}))

	r.Get("/api/scores", h.GetScores)
	r.Post("/api/scores", h.CreateScore)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server running on :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, r))
}

func buildDSN() string {
	host := os.Getenv("PSQL_HOST")
	port := os.Getenv("PSQL_PORT")
	user := os.Getenv("PSQL_USER")
	password := os.Getenv("PSQL_PASSWORD")
	dbname := os.Getenv("PSQL_DATABASE")
	sslmode := os.Getenv("PSQL_SSLMODE")

	if host == "" || user == "" || password == "" || dbname == "" {
		log.Fatal("PSQL_HOST, PSQL_USER, PSQL_PASSWORD, PSQL_DATABASE are required")
	}
	if port == "" {
		port = "5432"
	}
	if sslmode == "" {
		sslmode = "disable"
	}

	return fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		host, port, user, password, dbname, sslmode,
	)
}
