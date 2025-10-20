package services

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"time"
)

type SynthesizeRequest struct {
	Text string `json:"text" binding:"required"`
	Language string `json:"language" binding:"required"`
}

type TTSService struct {
	cache map[string][]byte
	waitChans map[string]chan any
}

func NewTTSService() (*TTSService) {
	return &TTSService{
		cache: make(map[string][]byte),
		waitChans: make(map[string]chan any),
	}
}

func (service TTSService) SynthesizeSpeech(req SynthesizeRequest) ([]byte, error) {
	messageHash := getMessageHash(req.Text)

	waitChan, exists := service.waitChans[messageHash]
	if exists {
		slog.Info("waiting for data", "messageHash", messageHash)
		<-waitChan
	}

	cached, exists := service.cache[messageHash]
	if exists {
		slog.Info("cache hit", "messageHash", messageHash)
		return cached, nil
	}

	slog.Info("cache miss", "messageHash", messageHash)

	service.waitChans[messageHash] = make(chan any)
	defer close(service.waitChans[messageHash])
	defer delete(service.waitChans, messageHash)

	client := http.Client{}

	reqData, err := json.Marshal(req)
	if err != nil {
		return nil, err
	}

	resp, err := client.Post("http://localhost:8001/synthesize", "application/json", bytes.NewBuffer(reqData))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != http.StatusOK {
		return nil, errors.New("failed to synthesize speech")
	}

	audioData, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	service.cache[messageHash] = audioData
	go func() {
		<- time.After(5 * time.Second)
		slog.Info("evicting cache", "messageHash", messageHash)
		delete(service.cache, messageHash)
	}()

	return audioData, nil
}

func getMessageHash(text string) string {
	hash := 0
	for _, char := range text {
		hash += int(char)
	}
	return fmt.Sprintf("%d", hash)
}