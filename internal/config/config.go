package config

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

// Config 保存应用的全部配置。
type Config struct {
	DeepSeek DeepSeekConfig `yaml:"deepseek"`
	ImageGen ImageGenConfig `yaml:"image_gen"`
	Output   OutputConfig   `yaml:"output"`
}

// DeepSeekConfig 配置 DeepSeek API。
type DeepSeekConfig struct {
	APIKey  string `yaml:"api_key"`
	Model   string `yaml:"model"`
	BaseURL string `yaml:"base_url"`
}

// ImageGenConfig 配置 FRW 文生图 API。
type ImageGenConfig struct {
	APIHost           string `yaml:"api_host"`
	APIKey            string `yaml:"api_key"`
	TemplateID        string `yaml:"template_id"`
	ClientUserID      string `yaml:"client_user_id"`
	Model             string `yaml:"model"`
	NegativePrompt    string `yaml:"negative_prompt"`
	PollIntervalSeconds int  `yaml:"poll_interval_seconds"`
	MaxPollSeconds    int    `yaml:"max_poll_seconds"`
}

// OutputConfig 配置输出壁纸规格。
type OutputConfig struct {
	Width     int    `yaml:"width"`
	Height    int    `yaml:"height"`
	Format    string `yaml:"format"`
	Directory string `yaml:"directory"`
}

// Default 返回默认配置。
func Default() *Config {
	return &Config{
		DeepSeek: DeepSeekConfig{
			Model:   "deepseek-chat",
			BaseURL: "https://api.deepseek.com/v1",
		},
		ImageGen: ImageGenConfig{
			TemplateID:          "3487741729447088128",
			PollIntervalSeconds: 5,
			MaxPollSeconds:      300,
		},
		Output: OutputConfig{
			Width:     2796,
			Height:    1290,
			Format:    "png",
			Directory: "./wallpapers",
		},
	}
}

// Load 从文件和环境变量加载配置。
// 配置文件优先级低于环境变量。
func Load(path string) (*Config, error) {
	cfg := Default()

	if path != "" {
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, fmt.Errorf("read config file: %w", err)
		}
		if err := yaml.Unmarshal(data, cfg); err != nil {
			return nil, fmt.Errorf("parse config file: %w", err)
		}
	}

	applyEnv(cfg)

	if cfg.DeepSeek.APIKey == "" {
		return nil, fmt.Errorf("deepseek api_key is required")
	}
	if cfg.ImageGen.APIHost == "" {
		return nil, fmt.Errorf("image_gen api_host is required")
	}
	if cfg.ImageGen.APIKey == "" {
		return nil, fmt.Errorf("image_gen api_key is required")
	}
	if cfg.ImageGen.ClientUserID == "" {
		return nil, fmt.Errorf("image_gen client_user_id is required")
	}

	return cfg, nil
}

func applyEnv(cfg *Config) {
	if v := os.Getenv("DEEPSEEK_API_KEY"); v != "" {
		cfg.DeepSeek.APIKey = v
	}
	if v := os.Getenv("DEEPSEEK_MODEL"); v != "" {
		cfg.DeepSeek.Model = v
	}
	if v := os.Getenv("DEEPSEEK_BASE_URL"); v != "" {
		cfg.DeepSeek.BaseURL = v
	}
	if v := os.Getenv("FRW_API_HOST"); v != "" {
		cfg.ImageGen.APIHost = v
	}
	if v := os.Getenv("FRW_API_KEY"); v != "" {
		cfg.ImageGen.APIKey = v
	}
	if v := os.Getenv("FRW_TEMPLATE_ID"); v != "" {
		cfg.ImageGen.TemplateID = v
	}
	if v := os.Getenv("FRW_CLIENT_USER_ID"); v != "" {
		cfg.ImageGen.ClientUserID = v
	}
	if v := os.Getenv("FRW_MODEL"); v != "" {
		cfg.ImageGen.Model = v
	}
	if v := os.Getenv("FRW_NEGATIVE_PROMPT"); v != "" {
		cfg.ImageGen.NegativePrompt = v
	}
	if v := os.Getenv("WALLPAPER_OUTPUT_DIR"); v != "" {
		cfg.Output.Directory = v
	}
}

// EnsureOutputDir 确保输出目录存在。
func (c *Config) EnsureOutputDir() error {
	return os.MkdirAll(c.Output.Directory, 0o755)
}

// OutputPath 根据基础文件名生成完整输出路径。
func (c *Config) OutputPath(base string) string {
	return filepath.Join(c.Output.Directory, base+"."+c.Output.Format)
}
