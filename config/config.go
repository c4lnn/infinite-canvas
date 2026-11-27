package config

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/caarlos0/env/v11"
	"github.com/joho/godotenv"
)

type Config struct {
	Port                  string `env:"PORT" envDefault:"8080"`
	BasePath              string `env:"NEXT_PUBLIC_BASE_PATH" envDefault:"/studio"`
	Sub2APIBaseURL        string `env:"SUB2API_BASE_URL"`
	Sub2APIGatewayBaseURL string `env:"SUB2API_GATEWAY_BASE_URL"`
	Sub2APICredentialKey  string `env:"SUB2API_CREDENTIAL_KEY"`
	JWTSecret             string `env:"JWT_SECRET" envDefault:"infinite-canvas"`
	JWTExpireHours        int    `env:"JWT_EXPIRE_HOURS" envDefault:"168"`
	StorageDriver         string `env:"STORAGE_DRIVER" envDefault:"sqlite"`
	DatabaseDSN           string `env:"DATABASE_DSN" envDefault:"data/infinite-canvas.db"`
	AILogDir              string `env:"AI_LOG_DIR" envDefault:"data/logs/ai-calls"`

	CredentialKeyBytes []byte `env:"-"`
}

var Cfg Config

func Load() error {
	_ = godotenv.Load()
	Cfg = Config{}
	if err := env.Parse(&Cfg); err != nil {
		return err
	}
	if strings.TrimSpace(os.Getenv("NEXT_PUBLIC_BASE_PATH")) == "" {
		if fallback := strings.TrimSpace(os.Getenv("BASE_PATH")); fallback != "" {
			Cfg.BasePath = fallback
		}
	}
	normalizeDockerSQLiteDSN("/app/data")
	if strings.TrimSpace(Cfg.JWTSecret) == "" || Cfg.JWTSecret == "infinite-canvas" {
		secret, err := randomSecret()
		if err != nil {
			return err
		}
		Cfg.JWTSecret = secret
	}
	return Validate(&Cfg)
}

func Validate(cfg *Config) error {
	basePath, err := normalizeBasePath(cfg.BasePath)
	if err != nil {
		return err
	}
	cfg.BasePath = basePath

	adminURL, err := normalizeUpstreamURL("SUB2API_BASE_URL", cfg.Sub2APIBaseURL)
	if err != nil {
		return err
	}
	cfg.Sub2APIBaseURL = adminURL

	gatewayURL, err := normalizeUpstreamURL("SUB2API_GATEWAY_BASE_URL", cfg.Sub2APIGatewayBaseURL)
	if err != nil {
		return err
	}
	cfg.Sub2APIGatewayBaseURL = gatewayURL

	keyBytes, err := decodeCredentialKey(cfg.Sub2APICredentialKey)
	if err != nil {
		return err
	}
	cfg.CredentialKeyBytes = keyBytes
	return nil
}

func normalizeBasePath(raw string) (string, error) {
	cleaned := strings.TrimSpace(raw)
	if cleaned == "" || cleaned == "/" {
		return "", errors.New("NEXT_PUBLIC_BASE_PATH 必须是非根子路径，例如 /studio")
	}
	if !strings.HasPrefix(cleaned, "/") || strings.HasPrefix(cleaned, "//") || strings.ContainsAny(cleaned, " \t\r\n?#@\\") {
		return "", fmt.Errorf("NEXT_PUBLIC_BASE_PATH 格式无效: %q", raw)
	}
	cleaned = strings.TrimRight(cleaned, "/")
	if cleaned == "" || strings.Contains(cleaned, "//") {
		return "", fmt.Errorf("NEXT_PUBLIC_BASE_PATH 格式无效: %q", raw)
	}
	reserved := map[string]bool{"/api": true, "/v1": true, "/admin": true, "/assets": true, "/login": true, "/keys": true}
	if reserved[strings.ToLower(cleaned)] {
		return "", fmt.Errorf("NEXT_PUBLIC_BASE_PATH 不能占用 Sub2API 保留路径: %s", cleaned)
	}
	return cleaned, nil
}

func normalizeUpstreamURL(envName string, raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", fmt.Errorf("缺少必需配置 %s", envName)
	}
	parsed, err := url.Parse(trimmed)
	if err != nil || parsed.Host == "" || parsed.User != nil || parsed.RawQuery != "" || parsed.Fragment != "" || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		return "", fmt.Errorf("%s 必须是有效的 http/https 基础地址", envName)
	}
	parsed.Path = strings.TrimRight(parsed.Path, "/")
	parsed.RawPath = ""
	return strings.TrimRight(parsed.String(), "/"), nil
}

func decodeCredentialKey(raw string) ([]byte, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return nil, errors.New("缺少必需配置 SUB2API_CREDENTIAL_KEY")
	}
	var decoded []byte
	if len(trimmed) == 64 {
		if b, err := hex.DecodeString(trimmed); err == nil && len(b) == 32 {
			decoded = b
		}
	}
	if len(decoded) != 32 {
		for _, enc := range []*base64.Encoding{base64.StdEncoding, base64.RawStdEncoding, base64.URLEncoding, base64.RawURLEncoding} {
			if b, err := enc.DecodeString(trimmed); err == nil && len(b) == 32 {
				decoded = b
				break
			}
		}
	}
	if len(decoded) != 32 && len(trimmed) == 32 {
		decoded = []byte(trimmed)
	}
	if len(decoded) != 32 {
		return nil, errors.New("SUB2API_CREDENTIAL_KEY 解码后必须为 32 字节（支持 64 位 hex、base64 或 32 字节字符串）")
	}
	allZero := true
	for _, b := range decoded {
		if b != 0 {
			allZero = false
			break
		}
	}
	if allZero {
		return nil, errors.New("SUB2API_CREDENTIAL_KEY 不能为全零密钥")
	}
	return decoded, nil
}

func normalizeDockerSQLiteDSN(appDataDir string) {
	driver := strings.ToLower(strings.TrimSpace(Cfg.StorageDriver))
	if driver != "" && driver != "sqlite" {
		return
	}
	dsn := strings.TrimSpace(Cfg.DatabaseDSN)
	if dsn == "" || dsn == ":memory:" || strings.HasPrefix(dsn, "file:") {
		return
	}
	pathPart, suffix := dsn, ""
	if index := strings.Index(dsn, "?"); index >= 0 {
		pathPart = dsn[:index]
		suffix = dsn[index:]
	}
	if filepath.IsAbs(pathPart) {
		return
	}
	slashPath := filepath.ToSlash(pathPart)
	if slashPath != "data" && !strings.HasPrefix(slashPath, "data/") {
		return
	}
	if _, err := os.Stat(appDataDir); err != nil {
		return
	}
	Cfg.DatabaseDSN = filepath.Join(filepath.Dir(appDataDir), filepath.FromSlash(slashPath)) + suffix
}

func randomSecret() (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}
