package handler

import (
	"log/slog"
	"tts/test/tts/api/services"

	"github.com/gin-gonic/gin"
)

type TTSHandler struct {
	ttsService *services.TTSService
}

func NewTTSHandler(r *gin.RouterGroup, ttsService *services.TTSService) {
	handler := TTSHandler{
		ttsService: ttsService,
	}

	r.POST("/synthesize", handler.Synthesize)
}

func (handler TTSHandler) Synthesize(c *gin.Context) {
	var req services.SynthesizeRequest
	err := c.BindJSON(&req)
	if err != nil {
		slog.Error("binding json", "err", err)
		c.JSON(400, gin.H{"error": "Invalid request"})
		return
	}

	data, err := handler.ttsService.SynthesizeSpeech(req)
	if err != nil {
		c.JSON(500, gin.H{"error": "Failed to synthesize speech"})
		return
	}

	c.Data(200, "audio/wav", data)
}
