package service

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"railwaychatplat/backend/internal/config"
)

func TestParseChatCompletionStream(t *testing.T) {
	tests := []struct {
		name    string
		body    string
		want    string
		wantErr bool
	}{
		{
			name: "sse delta string",
			body: strings.Join([]string{
				`data: {"choices":[{"delta":{"content":"你好"}}]}`,
				`data: {"choices":[{"delta":{"content":"，世界"}}]}`,
				`data: [DONE]`,
			}, "\n"),
			want: "你好，世界",
		},
		{
			name: "sse message content array",
			body: strings.Join([]string{
				`data: {"choices":[{"message":{"content":[{"type":"text","text":"数组内容"}]}}]}`,
				`data: [DONE]`,
			}, "\n"),
			want: "数组内容",
		},
		{
			name: "non stream chat completion json",
			body: `{"choices":[{"message":{"content":"非流式内容"}}]}`,
			want: "非流式内容",
		},
		{
			name: "responses output text fallback",
			body: `{"output_text":"直接输出"}`,
			want: "直接输出",
		},
		{
			name:    "empty provider body",
			body:    `data: [DONE]`,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseChatCompletionStream([]byte(tt.body))
			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tt.want {
				t.Fatalf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestOpenAICompatibleChatParsesStreamedProviderContent(t *testing.T) {
	provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/chat/completions" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer test-key" {
			t.Fatalf("unexpected authorization header: %s", got)
		}

		var payload map[string]any
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Fatalf("decode payload: %v", err)
		}
		if payload["enable_thinking"] != true {
			t.Fatalf("enable_thinking = %v, want true", payload["enable_thinking"])
		}
		if payload["result_format"] != "message" {
			t.Fatalf("result_format = %v, want message", payload["result_format"])
		}
		if payload["stream"] != true {
			t.Fatalf("stream = %v, want true", payload["stream"])
		}

		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprint(w, strings.Join([]string{
			`data: {"choices":[{"delta":{"content":[{"type":"text","text":"模型"}]}}]}`,
			`data: {"choices":[{"delta":{"content":[{"type":"text","text":"回复"}]}}]}`,
			`data: [DONE]`,
		}, "\n"))
	}))
	defer provider.Close()

	service := &ChatService{httpClient: provider.Client()}
	got, err := service.openAICompatibleChat(
		context.Background(),
		"qwen",
		config.ProviderConfig{
			APIKey:    "test-key",
			BaseURL:   provider.URL,
			ChatModel: "qwen-plus",
		},
		"测试问题",
		nil,
		PageContext{},
		nil,
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "模型回复" {
		t.Fatalf("got %q, want %q", got, "模型回复")
	}
}
