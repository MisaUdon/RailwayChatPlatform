package handler

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"railwaychatplat/backend/internal/dto"
	"railwaychatplat/backend/internal/service"
)

type ChatHandler struct {
	service        *service.ChatService
	maxUploadBytes int64
}

func NewChatHandler(chatService *service.ChatService, maxUploadBytes int64) *ChatHandler {
	return &ChatHandler{service: chatService, maxUploadBytes: maxUploadBytes}
}

func (h *ChatHandler) SendMessage(c *gin.Context) {
	if err := c.Request.ParseMultipartForm(h.maxUploadBytes); err != nil {
		c.JSON(http.StatusBadRequest, dto.Failure(3001, "invalid multipart request or file too large", requestID(c)))
		return
	}

	form := c.Request.MultipartForm
	uploads := form.File["files"]
	if len(uploads) == 0 {
		uploads = form.File["attachments"]
	}

	result, err := h.service.SendMessage(c.Request.Context(), service.SendMessageInput{
		SessionID:        c.PostForm("session_id"),
		Provider:         c.PostForm("provider"),
		Message:          c.PostForm("message"),
		Files:            uploads,
		AudioTranscripts: parseAudioTranscripts(c.PostForm("audio_transcripts")),
		CurrentPage: service.PageContext{
			Enabled: c.PostForm("use_current_page") == "true",
			URL:     c.PostForm("page_url"),
			Title:   c.PostForm("page_title"),
			Text:    c.PostForm("page_text"),
		},
	})
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.Failure(3002, err.Error(), requestID(c)))
		return
	}

	c.JSON(http.StatusOK, dto.Success(result, requestID(c)))
}

func (h *ChatHandler) History(c *gin.Context) {
	sessionID := c.Param("session_id")
	history, err := h.service.History(c.Request.Context(), sessionID)
	if err != nil {
		status := http.StatusInternalServerError
		code := 3003
		if errors.Is(err, gorm.ErrRecordNotFound) {
			status = http.StatusNotFound
			code = 3004
		}
		c.JSON(status, dto.Failure(code, "chat session not found", requestID(c)))
		return
	}
	c.JSON(http.StatusOK, dto.Success(history, requestID(c)))
}

func parseAudioTranscripts(value string) []service.AudioTranscript {
	if value == "" {
		return nil
	}
	var transcripts []service.AudioTranscript
	if err := json.Unmarshal([]byte(value), &transcripts); err != nil {
		return nil
	}
	return transcripts
}

func requestID(c *gin.Context) string {
	value, _ := c.Get("request_id")
	id, _ := value.(string)
	return id
}
