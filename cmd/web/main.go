package main

import (
	"log"
	"net/http"

	"portfolio/internal/web"
)

func main() {
	handler, err := web.NewHandler()
	if err != nil {
		log.Fatalf("erro ao carregar templates: %v", err)
	}

	server := &http.Server{
		Addr:    ":8080",
		Handler: web.Routes(handler),
	}

	log.Println("servidor rodando em http://localhost:8080")
	if err := server.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}
