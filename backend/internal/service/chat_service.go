package service

import (
	"bufio"
	"bytes"
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"gorm.io/gorm"

	"railwaychatplat/backend/internal/config"
	"railwaychatplat/backend/internal/model"
)

const (
	roleUser      = "user"
	roleAssistant = "assistant"
)

type ChatService struct {
	db             *gorm.DB
	uploadDir      string
	maxUploadBytes int64
	ai             config.AIConfig
	httpClient     *http.Client
}

type SendMessageInput struct {
	SessionID        string
	Provider         string
	Message          string
	Files            []*multipart.FileHeader
	CurrentPage      PageContext
	AudioTranscripts []AudioTranscript
}

type PageContext struct {
	Enabled bool
	URL     string
	Title   string
	Text    string
}

type AudioTranscript struct {
	Name string `json:"name"`
	Text string `json:"text"`
}

type ChatResponse struct {
	Session     model.ChatSession  `json:"session"`
	UserMessage model.ChatMessage  `json:"user_message"`
	Answer      model.ChatMessage  `json:"answer"`
	Attachments []model.Attachment `json:"attachments"`
	ModelStatus string             `json:"model_status"`
}

type ChatHistory struct {
	Session     model.ChatSession   `json:"session"`
	Messages    []model.ChatMessage `json:"messages"`
	Attachments []model.Attachment  `json:"attachments"`
}

func NewChatService(db *gorm.DB, cfg config.Config) *ChatService {
	return &ChatService{
		db:             db,
		uploadDir:      cfg.UploadDir,
		maxUploadBytes: cfg.MaxUploadBytes,
		ai:             cfg.AI,
		httpClient:     &http.Client{Timeout: 60 * time.Second},
	}
}

func (s *ChatService) SendMessage(ctx context.Context, input SendMessageInput) (ChatResponse, error) {
	message := strings.TrimSpace(input.Message)
	if message == "" && len(input.Files) == 0 {
		return ChatResponse{}, fmt.Errorf("message or attachment is required")
	}

	provider := normalizeProvider(input.Provider, s.ai.DefaultProvider)
	now := time.Now()
	session, err := s.ensureSession(ctx, input.SessionID, provider, titleFromMessage(message), now)
	if err != nil {
		return ChatResponse{}, err
	}

	userMessage := model.ChatMessage{
		ID:        newID("msg"),
		SessionID: session.ID,
		Role:      roleUser,
		Content:   message,
		Provider:  provider,
		CreatedAt: now,
	}

	var attachments []model.Attachment
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&userMessage).Error; err != nil {
			return err
		}
		saved, err := s.saveAttachments(ctx, tx, session.ID, userMessage.ID, input.Files)
		if err != nil {
			return err
		}
		attachments = saved
		return tx.Model(&model.ChatSession{}).
			Where("id = ?", session.ID).
			Updates(map[string]any{"updated_at": now, "provider": provider}).Error
	})
	if err != nil {
		return ChatResponse{}, fmt.Errorf("save user message: %w", err)
	}

	answerText, status := s.callModel(ctx, provider, message, attachments, input.CurrentPage, input.AudioTranscripts)
	answer := model.ChatMessage{
		ID:        newID("msg"),
		SessionID: session.ID,
		Role:      roleAssistant,
		Content:   answerText,
		Provider:  provider,
		CreatedAt: time.Now(),
	}
	if err := s.db.WithContext(ctx).Create(&answer).Error; err != nil {
		return ChatResponse{}, fmt.Errorf("save assistant message: %w", err)
	}

	session.UpdatedAt = answer.CreatedAt
	session.Provider = provider
	_ = s.db.WithContext(ctx).Model(&model.ChatSession{}).Where("id = ?", session.ID).Update("updated_at", answer.CreatedAt).Error

	return ChatResponse{
		Session:     session,
		UserMessage: userMessage,
		Answer:      answer,
		Attachments: attachments,
		ModelStatus: status,
	}, nil
}

func (s *ChatService) History(ctx context.Context, sessionID string) (ChatHistory, error) {
	var session model.ChatSession
	if err := s.db.WithContext(ctx).First(&session, "id = ?", sessionID).Error; err != nil {
		return ChatHistory{}, fmt.Errorf("load session: %w", err)
	}

	var messages []model.ChatMessage
	if err := s.db.WithContext(ctx).Where("session_id = ?", sessionID).Order("created_at asc").Find(&messages).Error; err != nil {
		return ChatHistory{}, fmt.Errorf("load messages: %w", err)
	}

	var attachments []model.Attachment
	if err := s.db.WithContext(ctx).Where("session_id = ?", sessionID).Order("created_at asc").Find(&attachments).Error; err != nil {
		return ChatHistory{}, fmt.Errorf("load attachments: %w", err)
	}

	return ChatHistory{Session: session, Messages: messages, Attachments: attachments}, nil
}

func (s *ChatService) ensureSession(ctx context.Context, sessionID, provider, title string, now time.Time) (model.ChatSession, error) {
	if strings.TrimSpace(sessionID) != "" {
		var existing model.ChatSession
		if err := s.db.WithContext(ctx).First(&existing, "id = ?", sessionID).Error; err == nil {
			return existing, nil
		} else if err != gorm.ErrRecordNotFound {
			return model.ChatSession{}, fmt.Errorf("load chat session: %w", err)
		}
	}

	if title == "" {
		title = "新的智能问答"
	}
	session := model.ChatSession{
		ID:        newID("ses"),
		Title:     title,
		Provider:  provider,
		CreatedAt: now,
		UpdatedAt: now,
	}
	if err := s.db.WithContext(ctx).Create(&session).Error; err != nil {
		return model.ChatSession{}, fmt.Errorf("create chat session: %w", err)
	}
	return session, nil
}

func (s *ChatService) saveAttachments(ctx context.Context, tx *gorm.DB, sessionID, messageID string, files []*multipart.FileHeader) ([]model.Attachment, error) {
	if len(files) == 0 {
		return nil, nil
	}

	dayDir := filepath.Join(s.uploadDir, time.Now().Format("20060102"))
	if err := os.MkdirAll(dayDir, 0o755); err != nil {
		return nil, fmt.Errorf("create upload directory: %w", err)
	}

	attachments := make([]model.Attachment, 0, len(files))
	for _, fileHeader := range files {
		if fileHeader.Size > s.maxUploadBytes {
			return nil, fmt.Errorf("%s exceeds upload limit", fileHeader.Filename)
		}

		src, err := fileHeader.Open()
		if err != nil {
			return nil, fmt.Errorf("open attachment: %w", err)
		}

		id := newID("att")
		ext := strings.ToLower(filepath.Ext(fileHeader.Filename))
		if ext == "" {
			ext = ".bin"
		}
		storagePath := filepath.Join(dayDir, id+ext)
		dst, err := os.Create(storagePath)
		if err != nil {
			_ = src.Close()
			return nil, fmt.Errorf("create attachment: %w", err)
		}

		written, copyErr := io.Copy(dst, src)
		closeErr := dst.Close()
		_ = src.Close()
		if copyErr != nil {
			return nil, fmt.Errorf("save attachment: %w", copyErr)
		}
		if closeErr != nil {
			return nil, fmt.Errorf("close attachment: %w", closeErr)
		}

		mimeType := fileHeader.Header.Get("Content-Type")
		if mimeType == "" {
			mimeType = detectMime(storagePath)
		}
		attachment := model.Attachment{
			ID:           id,
			SessionID:    sessionID,
			MessageID:    messageID,
			OriginalName: filepath.Base(fileHeader.Filename),
			StoragePath:  storagePath,
			MimeType:     mimeType,
			SizeBytes:    written,
			Kind:         attachmentKind(mimeType, ext),
			CreatedAt:    time.Now(),
		}
		if err := tx.WithContext(ctx).Create(&attachment).Error; err != nil {
			return nil, fmt.Errorf("record attachment: %w", err)
		}
		attachments = append(attachments, attachment)
	}

	return attachments, nil
}

func (s *ChatService) callModel(ctx context.Context, provider, message string, attachments []model.Attachment, page PageContext, audioTranscripts []AudioTranscript) (string, string) {
	providerConfig, ok := s.providerConfig(provider)
	if !ok {
		return "当前模型提供方不受支持。请检查 DEFAULT_PROVIDER 是否配置为 qwen。", "invalid_provider"
	}
	if providerConfig.APIKey == "" {
		return "当前未配置 " + provider + " API Key。请在项目根目录 `.env` 中填写对应模型配置，并重启后端。", "missing_api_key"
	}

	answer, err := s.openAICompatibleChat(ctx, provider, providerConfig, message, attachments, page, audioTranscripts)
	if err != nil {
		return "模型调用失败：" + err.Error(), "model_error"
	}
	return answer, "ok"
}

func (s *ChatService) providerConfig(provider string) (config.ProviderConfig, bool) {
	switch provider {
	case "qwen":
		return s.ai.Qwen, true
	default:
		return config.ProviderConfig{}, false
	}
}

func (s *ChatService) openAICompatibleChat(ctx context.Context, provider string, cfg config.ProviderConfig, message string, attachments []model.Attachment, page PageContext, audioTranscripts []AudioTranscript) (string, error) {
	modelName := cfg.ChatModel
	if hasImage(attachments) && cfg.VisionModel != "" {
		modelName = cfg.VisionModel
	}
	if modelName == "" {
		return "", fmt.Errorf("%s model is empty", provider)
	}

	userParts := []map[string]any{{"type": "text", "text": buildPrompt(message, attachments, page, audioTranscripts)}}
	for _, attachment := range attachments {
		if attachment.Kind != "image" {
			continue
		}
		dataURL, err := fileToDataURL(attachment.StoragePath, attachment.MimeType)
		if err != nil {
			return "", err
		}
		userParts = append(userParts, map[string]any{
			"type": "image_url",
			"image_url": map[string]any{
				"url": dataURL,
			},
		})
	}

	payload := map[string]any{
		"model": modelName,
		"messages": []map[string]any{
			{"role": "system", "content": systemPrompt()},
			{"role": "user", "content": userParts},
		},
		"enable_thinking": true,
		"enable_search":   true,
		"search_options": map[string]any{
			"search_strategy": "agent_max",
		},
		"result_format":      "message",
		"stream":             true,
		"incremental_output": true,
		"temperature":        0.3,
	}
	body, _ := json.Marshal(payload)

	baseURL := strings.TrimRight(cfg.BaseURL, "/")
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, baseURL+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+cfg.APIKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	respBody, _ := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("provider returned HTTP %d: %s", resp.StatusCode, string(respBody))
	}
	return parseChatCompletionStream(respBody)
}

func buildPrompt(message string, attachments []model.Attachment, page PageContext, audioTranscripts []AudioTranscript) string {
	var builder strings.Builder
	builder.WriteString("用户问题：")
	builder.WriteString(emptyAsPlaceholder(message))
	builder.WriteString("\n\n本地平台背景：一个以“2026年1月18日，西班牙南部科尔多瓦省阿达穆兹（Adamuz）附近发生了一起极为惨烈的高速列车脱轨相撞事故”作为案例分析，开展的高速铁路信息化相关技术科普的平台。\n")
	if page.Enabled {
		builder.WriteString("\n当前页面上下文：\n")
		if page.Title != "" {
			builder.WriteString("- 页面标题：")
			builder.WriteString(trimRunes(page.Title, 200))
			builder.WriteString("\n")
		}
		if page.URL != "" {
			builder.WriteString("- 页面地址：")
			builder.WriteString(trimRunes(page.URL, 500))
			builder.WriteString("\n")
		}
		if page.Text != "" {
			builder.WriteString("- 页面可见文本快照：\n")
			builder.WriteString(trimRunes(page.Text, 12000))
			builder.WriteString("\n")
		}
		builder.WriteString("用户要求“结合当前页面”时，必须优先分析以上页面快照，在输出中不要声称已通过 web_extractor 直接访问该页面。\n")
	}
	transcriptsByName := audioTranscriptsByName(audioTranscripts)
	if len(attachments) > 0 {
		builder.WriteString("\n附件信息：\n")
		for _, attachment := range attachments {
			builder.WriteString("- ")
			builder.WriteString(attachment.OriginalName)
			builder.WriteString("，类型：")
			builder.WriteString(attachment.MimeType)
			if attachment.Kind == "audio" {
				if transcript := transcriptsByName[attachment.OriginalName]; transcript != "" {
					builder.WriteString("，说明：这是用户录制或上传的语音附件，已完成浏览器语音转写；请在回答中结合转写文本分析。")
					builder.WriteString("\n  音频转写内容：")
					builder.WriteString(trimRunes(transcript, 6000))
				} else {
					builder.WriteString("，说明：这是用户录制或上传的语音附件，但本次没有收到可用转写文本；不要猜测音频内容。")
				}
			}
			if snippet := readTextSnippet(attachment); snippet != "" {
				builder.WriteString("\n  文本摘录：")
				builder.WriteString(snippet)
			}
			builder.WriteString("\n")
		}
	}
	return builder.String()
}

func systemPrompt() string {
	return "你是高铁事故信息化分析与科普者，需要你结合已知内容并调用web_search工具进行在线搜索后输出，具体要求如下：1.回答使用中文，对于专有名词或地名，可在后方使用圆括号给出英语学术名称；\n 2.输出逻辑结构清晰，分段落与等级标题，必要时使用编号或列表，避免使用Emoji作为提示符，避免使用md语法输出表格；\n3.对于分析，需要你以专业的口吻进行陈述，对解释技术有帮助时，结合当前事故案例说明\n 4.如果用户上传了附件，必须结合附件信息回答问题，如果不能正确识别附件，不做猜测，告知用户无法识别的原因；\n5.默认必须主动使用web_search核验事实、补充最新公开信息；\n6.当用户要求“结合当前页面”时，必须优先分析用户消息中提供的当前页面上下文；如果上下文包含公网URL，可在需要时使用web_extractor抽取该URL内容；如果是localhost、127.0.0.1或内网页面，只能依据用户消息中提供的页面快照分析，不要声称已经直接访问本地页面；"
}

func parseResponseText(data []byte) (string, bool) {
	var parsed struct {
		OutputText string `json:"output_text"`
		Output     []struct {
			Type    string `json:"type"`
			Content []struct {
				Type string `json:"type"`
				Text string `json:"text"`
			} `json:"content"`
		} `json:"output"`
	}
	if err := json.Unmarshal(data, &parsed); err != nil {
		return "", false
	}
	if text := strings.TrimSpace(parsed.OutputText); text != "" {
		return text, true
	}

	var builder strings.Builder
	for _, item := range parsed.Output {
		if item.Type != "" && item.Type != "message" {
			continue
		}
		for _, content := range item.Content {
			if content.Type != "" && content.Type != "output_text" && content.Type != "text" {
				continue
			}
			if text := strings.TrimSpace(content.Text); text != "" {
				if builder.Len() > 0 {
					builder.WriteString("\n")
				}
				builder.WriteString(text)
			}
		}
	}
	text := strings.TrimSpace(builder.String())
	return text, text != ""
}

func parseChatCompletionStream(data []byte) (string, error) {
	text, err := parseChatCompletionSSE(data)
	if err != nil {
		return "", err
	}
	if text != "" {
		return text, nil
	}
	if text, ok := parseChatCompletionJSON(data); ok {
		return text, nil
	}
	if text, ok := parseResponseText(data); ok {
		return text, nil
	}
	return "", fmt.Errorf("provider returned empty streamed content")
}

func parseChatCompletionSSE(data []byte) (string, error) {
	scanner := bufio.NewScanner(bytes.NewReader(data))
	scanner.Buffer(make([]byte, 1024), 2<<20)

	var builder strings.Builder
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || !strings.HasPrefix(line, "data:") {
			continue
		}
		line = strings.TrimSpace(strings.TrimPrefix(line, "data:"))
		if line == "[DONE]" {
			break
		}

		var chunk struct {
			Choices []struct {
				Delta struct {
					Content json.RawMessage `json:"content"`
				} `json:"delta"`
				Message struct {
					Content json.RawMessage `json:"content"`
				} `json:"message"`
			} `json:"choices"`
		}
		if err := json.Unmarshal([]byte(line), &chunk); err != nil {
			continue
		}
		for _, choice := range chunk.Choices {
			appendRawContent(&builder, choice.Delta.Content)
			appendRawContent(&builder, choice.Message.Content)
		}
	}
	if err := scanner.Err(); err != nil {
		return "", err
	}
	text := strings.TrimSpace(builder.String())
	return text, nil
}

func parseChatCompletionJSON(data []byte) (string, bool) {
	var parsed struct {
		Choices []struct {
			Delta struct {
				Content json.RawMessage `json:"content"`
			} `json:"delta"`
			Message struct {
				Content json.RawMessage `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(data, &parsed); err != nil {
		return "", false
	}

	var builder strings.Builder
	for _, choice := range parsed.Choices {
		appendRawContent(&builder, choice.Delta.Content)
		appendRawContent(&builder, choice.Message.Content)
	}
	text := strings.TrimSpace(builder.String())
	return text, text != ""
}

func appendRawContent(builder *strings.Builder, raw json.RawMessage) {
	if text := rawContentText(raw); text != "" {
		builder.WriteString(text)
	}
}

func rawContentText(raw json.RawMessage) string {
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return ""
	}

	var text string
	if err := json.Unmarshal(raw, &text); err == nil {
		return text
	}

	var parts []struct {
		Type string `json:"type"`
		Text string `json:"text"`
	}
	if err := json.Unmarshal(raw, &parts); err == nil {
		var builder strings.Builder
		for _, part := range parts {
			if part.Type != "" && part.Type != "text" && part.Type != "output_text" {
				continue
			}
			if strings.TrimSpace(part.Text) == "" {
				continue
			}
			if builder.Len() > 0 {
				builder.WriteString("\n")
			}
			builder.WriteString(part.Text)
		}
		return builder.String()
	}

	var object struct {
		Type    string `json:"type"`
		Text    string `json:"text"`
		Content string `json:"content"`
	}
	if err := json.Unmarshal(raw, &object); err == nil {
		if object.Type != "" && object.Type != "text" && object.Type != "output_text" {
			return ""
		}
		if strings.TrimSpace(object.Text) != "" {
			return object.Text
		}
		return object.Content
	}
	return ""
}

func audioTranscriptsByName(transcripts []AudioTranscript) map[string]string {
	byName := make(map[string]string, len(transcripts))
	for _, item := range transcripts {
		name := strings.TrimSpace(item.Name)
		text := strings.TrimSpace(item.Text)
		if name == "" || text == "" {
			continue
		}
		byName[name] = text
	}
	return byName
}

func readTextSnippet(attachment model.Attachment) string {
	if attachment.Kind != "text" {
		return ""
	}
	data, err := os.ReadFile(attachment.StoragePath)
	if err != nil {
		return ""
	}
	text := strings.TrimSpace(string(data))
	const limit = 3000
	if len([]rune(text)) > limit {
		runes := []rune(text)
		text = string(runes[:limit]) + "……"
	}
	return text
}

func fileToDataURL(path, mimeType string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("read image attachment: %w", err)
	}
	return "data:" + mimeType + ";base64," + base64.StdEncoding.EncodeToString(data), nil
}

func detectMime(path string) string {
	file, err := os.Open(path)
	if err != nil {
		return "application/octet-stream"
	}
	defer file.Close()
	buffer := make([]byte, 512)
	n, _ := file.Read(buffer)
	return http.DetectContentType(buffer[:n])
}

func attachmentKind(mimeType, ext string) string {
	switch {
	case strings.HasPrefix(mimeType, "image/"):
		return "image"
	case strings.HasPrefix(mimeType, "audio/") || ext == ".webm" || ext == ".m4a" || ext == ".mp3" || ext == ".wav":
		return "audio"
	case strings.HasPrefix(mimeType, "text/") || ext == ".md":
		return "text"
	case strings.Contains(mimeType, "pdf") || ext == ".pdf":
		return "pdf"
	default:
		return "file"
	}
}

func hasImage(attachments []model.Attachment) bool {
	for _, attachment := range attachments {
		if attachment.Kind == "image" {
			return true
		}
	}
	return false
}

func normalizeProvider(provider, fallback string) string {
	provider = strings.ToLower(strings.TrimSpace(provider))
	if provider == "" {
		provider = strings.ToLower(strings.TrimSpace(fallback))
	}
	switch provider {
	case "qwen":
		return provider
	default:
		return "qwen"
	}
}

func titleFromMessage(message string) string {
	runes := []rune(strings.TrimSpace(message))
	if len(runes) > 24 {
		return string(runes[:24]) + "…"
	}
	return string(runes)
}

func emptyAsPlaceholder(value string) string {
	if strings.TrimSpace(value) == "" {
		return "（用户仅上传了附件）"
	}
	return strings.TrimSpace(value)
}

func trimRunes(value string, limit int) string {
	text := strings.TrimSpace(value)
	if limit <= 0 {
		return text
	}
	runes := []rune(text)
	if len(runes) <= limit {
		return text
	}
	return string(runes[:limit]) + "……"
}

func newID(prefix string) string {
	buffer := make([]byte, 12)
	if _, err := rand.Read(buffer); err != nil {
		return fmt.Sprintf("%s_%d", prefix, time.Now().UnixNano())
	}
	return prefix + "_" + hex.EncodeToString(buffer)
}
