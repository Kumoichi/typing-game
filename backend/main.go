package main

import (
	"embed"
	"log"
	"os"

	"github.com/Kumoichi/typing-game/backend/interfaces/api"
	"github.com/joho/godotenv"
)

//go:embed sql/migrations/*.sql
var migrations embed.FS

func main() {
	_ = godotenv.Load()

	switch os.Getenv("APPLICATION_TYPE") {
	case "api":
		api.Serve(migrations)
	default:
		log.Fatal("undefined argument: APPLICATION_TYPE must be 'api'")
	}
}
