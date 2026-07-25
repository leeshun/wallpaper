package main

import (
	"bytes"
	"context"
	"flag"
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"os"
	"strings"
	"time"

	"github.com/leeshun/wallpaper/internal/config"
	"github.com/leeshun/wallpaper/internal/imagegen/frw"
	"github.com/leeshun/wallpaper/internal/prompt/deepseek"
	"github.com/leeshun/wallpaper/internal/resize"
	"github.com/leeshun/wallpaper/pkg/models"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	var (
		configPath = flag.String("config", "", "Path to config file")
		topic      = flag.String("topic", "", "Wallpaper topic (required)")
		style      = flag.String("style", "", "Visual style, e.g. minimalist, abstract")
		mood       = flag.String("mood", "", "Mood, e.g. calm, energetic")
	)
	flag.Parse()

	if *topic == "" {
		return fmt.Errorf("--topic is required")
	}

	cfg, err := config.Load(*configPath)
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	if err := cfg.EnsureOutputDir(); err != nil {
		return fmt.Errorf("create output directory: %w", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	fmt.Println("Generating prompt with DeepSeek...")
	promptGen := deepseek.NewGenerator(cfg.DeepSeek.APIKey, cfg.DeepSeek.Model, cfg.DeepSeek.BaseURL)
	prompt, err := promptGen.Generate(ctx, models.GenerateRequest{
		Topic: *topic,
		Style: *style,
		Mood:  *mood,
	})
	if err != nil {
		return fmt.Errorf("generate prompt: %w", err)
	}
	fmt.Printf("Prompt: %s\n\n", prompt)

	fmt.Println("Generating image...")
	imageClient := frw.NewClient(
		cfg.ImageGen.APIHost,
		cfg.ImageGen.APIKey,
		cfg.ImageGen.TemplateID,
		cfg.ImageGen.ClientUserID,
		cfg.ImageGen.Model,
		cfg.ImageGen.NegativePrompt,
		cfg.ImageGen.PollIntervalSeconds,
		cfg.ImageGen.MaxPollSeconds,
	)
	imgData, err := imageClient.Generate(ctx, prompt, cfg.Output.Width, cfg.Output.Height)
	if err != nil {
		return fmt.Errorf("generate image: %w", err)
	}
	fmt.Printf("Received %d bytes of image data\n", len(imgData))

	img, format, err := image.Decode(bytes.NewReader(imgData))
	if err != nil {
		return fmt.Errorf("decode generated image: %w", err)
	}
	fmt.Printf("Decoded image format: %s, original size: %s\n", format, img.Bounds().Size())

	resized, err := resize.FitToSize(img, cfg.Output.Width, cfg.Output.Height)
	if err != nil {
		return fmt.Errorf("resize image: %w", err)
	}

	filename := generateFilename(*topic)
	outputPath := cfg.OutputPath(filename)
	if err := saveImage(outputPath, resized, cfg.Output.Format); err != nil {
		return fmt.Errorf("save image: %w", err)
	}

	fmt.Printf("Wallpaper saved to: %s\n", outputPath)
	return nil
}

func generateFilename(topic string) string {
	// 简单清理，避免非法字符
	clean := strings.ReplaceAll(topic, " ", "_")
	clean = strings.ReplaceAll(clean, "/", "-")
	clean = strings.ReplaceAll(clean, "\\", "-")
	clean = strings.ReplaceAll(clean, ":", "-")
	return fmt.Sprintf("%s_%d", clean, time.Now().Unix())
}

func saveImage(path string, img image.Image, format string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()

	switch strings.ToLower(format) {
	case "jpg", "jpeg":
		return jpeg.Encode(f, img, &jpeg.Options{Quality: 95})
	case "png":
		return png.Encode(f, img)
	default:
		return fmt.Errorf("unsupported output format: %s", format)
	}
}
