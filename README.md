# Wallpaper

一个用于生成 iPhone 壁纸的命令行工具。

它会先调用 DeepSeek AI 根据你的主题和风格生成高质量的英文文生图 prompt，再调用 [FRW 文生图 API](https://frw-dreamaiai-doc.aiaiartist.com/docs/api/templates/text-to-image/) 异步生成图片，最后裁剪为 iPhone 通用高清尺寸（2796×1290）并保存。

## 功能

- 通过 DeepSeek API 自动生成文生图推荐词
- 调用 FRW 文生图 API（异步任务 + 轮询结果）
- 自动按模型限制计算最大可用生成尺寸，再缩放至 iPhone 壁纸尺寸
- 支持配置文件和环境变量

## 安装

```bash
go build -o wallpaper ./cmd/wallpaper
```

## 快速开始

### 1. 配置

复制示例配置并填写你的 API Key：

```bash
cp config.example.yaml config.yaml
```

`config.yaml` 示例：

```yaml
deepseek:
  api_key: sk-your-deepseek-key
  model: deepseek-chat
  base_url: https://api.deepseek.com/v1

image_gen:
  api_host: https://your-frw-api-host.com
  api_key: pak-your-frw-key
  template_id: "3487741729447088128"
  client_user_id: user-001
  model: flux
  negative_prompt: "blurry, watermark, lowres, bad anatomy"
  poll_interval_seconds: 5
  max_poll_seconds: 300

output:
  width: 2796
  height: 1290
  format: png
  directory: ./wallpapers
```

或使用环境变量：

```bash
export DEEPSEEK_API_KEY=sk-your-deepseek-key
export FRW_API_HOST=https://your-frw-api-host.com
export FRW_API_KEY=pak-your-frw-key
export FRW_CLIENT_USER_ID=user-001
export FRW_MODEL=flux
export WALLPAPER_OUTPUT_DIR=./wallpapers
```

### 2. 生成壁纸

```bash
./wallpaper generate --topic "极光" --style "极简抽象" --config ./config.yaml
```

输出示例：

```text
Generating prompt with DeepSeek...
Prompt: A breathtaking aurora borealis dancing across a serene arctic sky, minimalist abstract style, soft pastel gradients...

Generating image...
FRW task submitted: 019e017204b77c0ca2870e6a139f5937
Polling task status...
Received 1234567 bytes of image data
Decoded image format: png, original size: (2048,945)
Wallpaper saved to: ./wallpapers/极光_1753406400.png
```

## 命令行参数

| 参数 | 说明 |
| --- | --- |
| `--config` | 配置文件路径 |
| `--topic` | 壁纸主题（必填） |
| `--style` | 视觉风格，如 `minimalist`、`abstract`、`cyberpunk` |
| `--mood` | 氛围，如 `calm`、`energetic`、`mysterious` |

## 关于图片尺寸

FRW 文生图 API 对尺寸有限制：

| 模型 | 最大边长 |
| --- | --- |
| `flux` | 2048 |
| `qwen` | 1920 |
| `ponyxl3d` | 1280 |

iPhone 15 Pro Max 壁纸尺寸为 2796×1290，超出上述限制。工具会自动按目标比例计算模型支持的最大生成尺寸（例如 `flux` 模型生成 2048×945），再使用高质量插值放大至 2796×1290。

## 项目结构

```
.
├── cmd/wallpaper/main.go          # CLI 入口
├── internal/
│   ├── config/                    # 配置加载
│   ├── prompt/deepseek/           # DeepSeek prompt 生成
│   ├── imagegen/frw/              # FRW 文生图 API 适配器
│   └── resize/                    # 图片尺寸调整
├── pkg/models/                    # 共享数据模型
├── config.example.yaml            # 示例配置
└── README.md
```

## 许可证

MIT
