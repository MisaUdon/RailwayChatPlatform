package database

import (
	"fmt"
	"time"

	"gorm.io/gorm"
)

type schemaMigration struct {
	Version   int `gorm:"primaryKey"`
	AppliedAt time.Time
}

type migration struct {
	version int
	apply   func(*gorm.DB) error
}

// migrations 是轻量级、可版本化的本地迁移器。迁移编译进 Go 程序，
// 后续交付单个可执行文件时无需额外携带 SQL 文件。
var migrations = []migration{
	{
		version: 1,
		apply: func(tx *gorm.DB) error {
			return tx.Exec(`
				CREATE TABLE IF NOT EXISTS chat_sessions (
					id TEXT PRIMARY KEY,
					title TEXT NOT NULL,
					provider TEXT NOT NULL,
					created_at DATETIME NOT NULL,
					updated_at DATETIME NOT NULL
				);
				CREATE TABLE IF NOT EXISTS chat_messages (
					id TEXT PRIMARY KEY,
					session_id TEXT NOT NULL,
					role TEXT NOT NULL,
					content TEXT NOT NULL,
					provider TEXT NOT NULL DEFAULT '',
					created_at DATETIME NOT NULL,
					FOREIGN KEY(session_id) REFERENCES chat_sessions(id) ON DELETE CASCADE
				);
				CREATE TABLE IF NOT EXISTS attachments (
					id TEXT PRIMARY KEY,
					session_id TEXT NOT NULL,
					message_id TEXT NOT NULL DEFAULT '',
					original_name TEXT NOT NULL,
					storage_path TEXT NOT NULL,
					mime_type TEXT NOT NULL,
					size_bytes INTEGER NOT NULL,
					kind TEXT NOT NULL,
					created_at DATETIME NOT NULL,
					FOREIGN KEY(session_id) REFERENCES chat_sessions(id) ON DELETE CASCADE
				);
				CREATE INDEX IF NOT EXISTS idx_chat_messages_session_created ON chat_messages(session_id, created_at);
				CREATE INDEX IF NOT EXISTS idx_attachments_session ON attachments(session_id);
			`).Error
		},
	},
	{
		version: 2,
		apply: func(tx *gorm.DB) error {
			return tx.Exec(`
				DROP TABLE IF EXISTS course_lessons;
				DROP TABLE IF EXISTS courses;
				DROP TABLE IF EXISTS event_timeline_items;
				DROP TABLE IF EXISTS event_facts;
				DROP TABLE IF EXISTS event_overviews;
				DROP TABLE IF EXISTS system_settings;
			`).Error
		},
	},
	{
		version: 3,
		apply: func(tx *gorm.DB) error {
			return tx.Exec(`
				DROP TABLE IF EXISTS course_lessons;
				DROP TABLE IF EXISTS courses;
				DROP TABLE IF EXISTS event_timeline_items;
				DROP TABLE IF EXISTS event_facts;
				DROP TABLE IF EXISTS event_overviews;
				DROP TABLE IF EXISTS system_settings;
			`).Error
		},
	},
}

func migrate(db *gorm.DB) error {
	if err := db.AutoMigrate(&schemaMigration{}); err != nil {
		return fmt.Errorf("create migration table: %w", err)
	}

	for _, item := range migrations {
		var count int64
		if err := db.Model(&schemaMigration{}).Where("version = ?", item.version).Count(&count).Error; err != nil {
			return fmt.Errorf("read migration %d: %w", item.version, err)
		}
		if count > 0 {
			continue
		}

		if err := db.Transaction(func(tx *gorm.DB) error {
			if err := item.apply(tx); err != nil {
				return err
			}
			return tx.Create(&schemaMigration{Version: item.version, AppliedAt: time.Now()}).Error
		}); err != nil {
			return fmt.Errorf("apply migration %d: %w", item.version, err)
		}
	}

	return nil
}
