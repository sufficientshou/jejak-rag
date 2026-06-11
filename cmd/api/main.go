package main

import (
	"log"
	"os"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/joho/godotenv"

	handler "jejak-rag/internal/delivery/http"
	"jejak-rag/internal/repository"
	"jejak-rag/internal/service"
)

func main() {
	godotenv.Load()

	port := os.Getenv("APP_PORT")
	if port == "" {
		port = "3000"
	}

	geminiAPIKey := os.Getenv("GEMINI_API_KEY")
	qdrantURL := os.Getenv("QDRANT_URL")
	qdrantCollection := os.Getenv("QDRANT_COLLECTION")

	vectorStore, err := repository.NewQdrantStore(qdrantURL, qdrantCollection, geminiAPIKey)
	if err != nil {
		log.Fatalf("failed to initialize vector store: %v", err)
	}

	ragService := service.NewRAGService(vectorStore, geminiAPIKey)
	ragHandler := handler.NewRAGHandler(ragService)

	app := fiber.New(fiber.Config{
		BodyLimit: 50 * 1024 * 1024,
	})

	app.Use(recover.New())
	app.Use(logger.New())
	app.Use(cors.New())

	api := app.Group("/api/v1")
	api.Post("/ingest", ragHandler.Ingest)
	api.Post("/query", ragHandler.Query)

	log.Fatal(app.Listen(":" + port))
}
