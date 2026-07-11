package model

import "time"

type ChatSession struct {
	ID        string    `gorm:"primaryKey" json:"id"`
	Title     string    `json:"title"`
	Provider  string    `json:"provider"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type ChatMessage struct {
	ID        string    `gorm:"primaryKey" json:"id"`
	SessionID string    `json:"session_id"`
	Role      string    `json:"role"`
	Content   string    `json:"content"`
	Provider  string    `json:"provider"`
	CreatedAt time.Time `json:"created_at"`
}

type Attachment struct {
	ID           string    `gorm:"primaryKey" json:"id"`
	SessionID    string    `json:"session_id"`
	MessageID    string    `json:"message_id"`
	OriginalName string    `json:"original_name"`
	StoragePath  string    `json:"-"`
	MimeType     string    `json:"mime_type"`
	SizeBytes    int64     `json:"size_bytes"`
	Kind         string    `json:"kind"`
	CreatedAt    time.Time `json:"created_at"`
}
