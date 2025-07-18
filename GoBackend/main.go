package main

import (
	"log"
	"os"
	"proj/handler"
	"proj/service"
	"github.com/joho/godotenv"
	"github.com/gin-gonic/gin"
)

func main() {
	_ = godotenv.Load(".env")
	baseURL := os.Getenv("INTERNAL_API_BASE_URL")
	token := os.Getenv("INTERNAL_API_TOKEN")

	if baseURL == "" || token == "" {
		log.Fatal("INTERNAL_API_BASE_URL and INTERNAL_API_TOKEN must be set")
	}

	// Initialize the handler with config
	handler.Init(service.NewPollService(baseURL, token))

	r := gin.Default()
	r.GET("/poll", handler.GetPolls)
	r.Run(":8081")
}
