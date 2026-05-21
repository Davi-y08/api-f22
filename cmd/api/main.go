package main

import (
	"log"
	"net/http"
	"os"

	httpServer "stealth-lens/internal/http"
	db "stealth-lens/internal/infra/database"
	"stealth-lens/internal/infra/security"
)

func main() {
	database := db.Connect()
	db.RunMigrations(database)
	security.LoadJWTConfig()

	router := httpServer.SetupRouter(database)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Println("servidor rodando na porta :" + port)
	if err := http.ListenAndServe(":"+port, router); err != nil {
		log.Fatal("erro ao inicializar servidor: ", err.Error())
	}
}
