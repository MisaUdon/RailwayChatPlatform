package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	AppEnv         string
	ServerPort     string
	DatabasePath   string
	UploadDir      string
	MaxUploadBytes int64
	AI             AIConfig
}

type AIConfig struct {
	DefaultProvider string
	Qwen            ProviderConfig
}

type ProviderConfig struct {
	APIKey      string
	BaseURL     string
	ChatModel   string
	VisionModel string
}

// Load 从环境变量读取配置。开发时会尝试读取当前目录或上级目录中的 .env；
// .env 不存在并不是错误，所有非敏感配置都有适合本地运行的默认值。
func Load() (Config, error) {
	projectRoot := findProjectRoot()
	envPath := filepath.Join(projectRoot, ".env")
	_ = godotenv.Overload(envPath)
	_ = loadRelaxedEnv(envPath)

	cfg := Config{
		AppEnv:         envOrDefault("APP_ENV", "development"),
		ServerPort:     envOrDefault("SERVER_PORT", "8080"),
		DatabasePath:   resolvePath(projectRoot, envOrDefault("DATABASE_PATH", "./data/app.db")),
		UploadDir:      resolvePath(projectRoot, envOrDefault("UPLOAD_DIR", "./data/uploads")),
		MaxUploadBytes: envInt64OrDefault("MAX_UPLOAD_MB", 10) * 1024 * 1024,
		AI: AIConfig{
			DefaultProvider: envOrDefault("DEFAULT_PROVIDER", "qwen"),
			Qwen: ProviderConfig{
				APIKey:      envOrDefault("QWEN_API_KEY", ""),
				BaseURL:     envOrDefault("QWEN_BASE_URL", "https://dashscope.aliyuncs.com/compatible-mode/v1"),
				ChatModel:   envOrDefault("QWEN_CHAT_MODEL", "qwen-plus"),
				VisionModel: envOrDefault("QWEN_VISION_MODEL", "qwen-vl-plus"),
			},
		},
	}

	if cfg.ServerPort == "" {
		return Config{}, fmt.Errorf("SERVER_PORT cannot be empty")
	}

	// 提前创建运行目录，使首次启动不需要用户手工准备 data 目录。
	if err := os.MkdirAll(filepath.Dir(cfg.DatabasePath), 0o755); err != nil {
		return Config{}, fmt.Errorf("create database directory: %w", err)
	}
	if err := os.MkdirAll(cfg.UploadDir, 0o755); err != nil {
		return Config{}, fmt.Errorf("create upload directory: %w", err)
	}

	return cfg, nil
}

// findProjectRoot 让程序从项目根目录、backend 目录或构建后的二进制启动时，
// 都把 data 和 .env 解析到同一个项目根目录。
func findProjectRoot() string {
	workingDirectory, err := os.Getwd()
	if err != nil {
		return "."
	}
	if root, ok := projectRootFrom(workingDirectory); ok {
		return root
	}

	executable, err := os.Executable()
	if err == nil {
		if root, ok := projectRootFrom(filepath.Dir(executable)); ok {
			return root
		}
	}

	return workingDirectory
}

func projectRootFrom(directory string) (string, bool) {
	for {
		if directoryExists(filepath.Join(directory, "backend")) && directoryExists(filepath.Join(directory, "frontend")) {
			return directory, true
		}
		parent := filepath.Dir(directory)
		if parent == directory {
			return "", false
		}
		directory = parent
	}
}

func resolvePath(root, value string) string {
	if filepath.IsAbs(value) {
		return value
	}
	return filepath.Clean(filepath.Join(root, value))
}

func directoryExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

func (c Config) Address() string {
	return ":" + c.ServerPort
}

func envOrDefault(key, fallback string) string {
	if value, ok := lookupEnv(key); ok {
		return value
	}
	return fallback
}

func envInt64OrDefault(key string, fallback int64) int64 {
	value, ok := lookupEnv(key)
	if !ok {
		return fallback
	}
	var parsed int64
	if _, err := fmt.Sscan(value, &parsed); err != nil || parsed <= 0 {
		return fallback
	}
	return parsed
}

func lookupEnv(key string) (string, bool) {
	if value, ok := os.LookupEnv(key); ok {
		trimmed := strings.TrimSpace(value)
		if trimmed != "" {
			return trimmed, true
		}
	}
	for _, entry := range os.Environ() {
		parts := strings.SplitN(entry, "=", 2)
		if len(parts) != 2 || strings.TrimSpace(parts[0]) != key {
			continue
		}
		trimmed := strings.TrimSpace(parts[1])
		if trimmed != "" {
			return trimmed, true
		}
	}
	return "", false
}

func loadRelaxedEnv(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}
		key := strings.TrimSpace(parts[0])
		value := strings.Trim(strings.TrimSpace(parts[1]), `"'`)
		if key == "" {
			continue
		}
		_ = os.Setenv(key, value)
	}
	return nil
}
