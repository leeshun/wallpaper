package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoad_DefaultValues(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "config.yaml")
	content := `
deepseek:
  api_key: test-key
image_gen:
  api_host: https://api.example.com
  api_key: frw-key
  client_user_id: user-001
`
	if err := os.WriteFile(cfgPath, []byte(content), 0o644); err != nil {
		t.Fatalf("write config: %v", err)
	}

	cfg, err := Load(cfgPath)
	if err != nil {
		t.Fatalf("load config: %v", err)
	}

	if cfg.DeepSeek.APIKey != "test-key" {
		t.Errorf("deepseek api_key = %q, want test-key", cfg.DeepSeek.APIKey)
	}
	if cfg.DeepSeek.Model != "deepseek-chat" {
		t.Errorf("deepseek model = %q, want deepseek-chat", cfg.DeepSeek.Model)
	}
	if cfg.ImageGen.TemplateID != "3487741729447088128" {
		t.Errorf("template_id = %q, want default", cfg.ImageGen.TemplateID)
	}
	if cfg.ImageGen.PollIntervalSeconds != 5 {
		t.Errorf("poll_interval = %d, want 5", cfg.ImageGen.PollIntervalSeconds)
	}
	if cfg.Output.Width != 2796 {
		t.Errorf("width = %d, want 2796", cfg.Output.Width)
	}
}

func TestLoad_EnvOverrides(t *testing.T) {
	t.Setenv("DEEPSEEK_API_KEY", "env-key")
	t.Setenv("FRW_API_HOST", "https://env.example.com")
	t.Setenv("FRW_API_KEY", "env-frw-key")
	t.Setenv("FRW_CLIENT_USER_ID", "env-user")

	cfg, err := Load("")
	if err != nil {
		t.Fatalf("load config: %v", err)
	}

	if cfg.DeepSeek.APIKey != "env-key" {
		t.Errorf("deepseek api_key = %q, want env-key", cfg.DeepSeek.APIKey)
	}
	if cfg.ImageGen.APIHost != "https://env.example.com" {
		t.Errorf("api_host = %q, want https://env.example.com", cfg.ImageGen.APIHost)
	}
	if cfg.ImageGen.APIKey != "env-frw-key" {
		t.Errorf("api_key = %q, want env-frw-key", cfg.ImageGen.APIKey)
	}
	if cfg.ImageGen.ClientUserID != "env-user" {
		t.Errorf("client_user_id = %q, want env-user", cfg.ImageGen.ClientUserID)
	}
}

func TestLoad_MissingRequired(t *testing.T) {
	os.Unsetenv("DEEPSEEK_API_KEY")
	os.Unsetenv("FRW_API_HOST")
	os.Unsetenv("FRW_API_KEY")
	os.Unsetenv("FRW_CLIENT_USER_ID")

	_, err := Load("")
	if err == nil {
		t.Fatalf("expected error for missing required fields, got nil")
	}
}
