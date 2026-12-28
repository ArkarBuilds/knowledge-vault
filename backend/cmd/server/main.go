package main

import (
	"log"
	"os"
	"net/http"

	"github.com/sashabaranov/go-openai"
	"github.com/joho/godotenv"

	"knowledge-vault/internal/ai"
	"knowledge-vault/internal/database"
	"knowledge-vault/internal/api"
	
)

func main() {
	
	err := godotenv.Load("../../.env")
	if err != nil {
		log.Fatal("Error loading .env file: ", err)
	}

	connStr := os.Getenv("DATABASE_URL")
	if connStr == "" {
		log.Fatal("Missing DATABASE_URL")
	}

	db, err := database.Connect(connStr)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	
	apiKey := os.Getenv("OPENAI_API_KEY")
	if apiKey == "" {
		log.Fatal("Missing OPENAI_API_KEY")
	}

	client := openai.NewClient(apiKey)

	api.RegisterRoutes()

	log.Println("Knowledge Vault server running on :8080")

	err = http.ListenAndServe(":8080", nil)
	if err != nil {
		log.Fatal ("Server error: ", err)
	}

	_ = client
	_ = ai.GenerateEmbedding




}