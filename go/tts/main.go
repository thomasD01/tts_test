package main

import (
	"tts/test/tts/api/handler"
	"tts/test/tts/api/services"

	"github.com/gin-gonic/gin"
)

func main() {
	engine := gin.Default()

	tts := engine.Group("/api/v1/tts")

	ttsService := services.NewTTSService()

	handler.NewTTSHandler(tts, ttsService)

	engine.Run(":8080")
}
