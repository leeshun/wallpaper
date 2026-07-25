package models

// GenerateRequest 是用户输入的生成请求。
type GenerateRequest struct {
	Topic string
	Style string
	Mood  string
}

// WallpaperSpec 定义输出壁纸的规格。
type WallpaperSpec struct {
	Width  int
	Height int
	Format string
}
