package frw

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// maxSizeByModel 记录各模型支持的最大边长（宽或高）。
// 文档：flux 120-2048，qwen 120-1920，ponyxl3d 120-1280。
var maxSizeByModel = map[string]int{
	"flux":     2048,
	"qwen":     1920,
	"ponyxl3d": 1280,
}

const defaultMaxSize = 2048

// Client 调用 FRW 文生图 API（异步任务模式）。
type Client struct {
	apiHost        string
	apiKey         string
	templateID     string
	clientUserID   string
	model          string
	negativePrompt string
	pollInterval   time.Duration
	maxPoll        time.Duration
	httpClient     *http.Client
}

// NewClient 创建 FRW Client。
func NewClient(apiHost, apiKey, templateID, clientUserID, model, negativePrompt string, pollIntervalSec, maxPollSec int) *Client {
	pollInterval := 5 * time.Second
	if pollIntervalSec > 0 {
		pollInterval = time.Duration(pollIntervalSec) * time.Second
	}
	maxPoll := 5 * time.Minute
	if maxPollSec > 0 {
		maxPoll = time.Duration(maxPollSec) * time.Second
	}

	return &Client{
		apiHost:        strings.TrimRight(apiHost, "/"),
		apiKey:         apiKey,
		templateID:     templateID,
		clientUserID:   clientUserID,
		model:          model,
		negativePrompt: negativePrompt,
		pollInterval:   pollInterval,
		maxPoll:        maxPoll,
		httpClient:     &http.Client{Timeout: 60 * time.Second},
	}
}

// Generate 提交文生图任务并轮询结果，最终返回图片二进制数据。
func (c *Client) Generate(ctx context.Context, prompt string, width, height int) ([]byte, error) {
	genW, genH := c.computeGenerationSize(width, height)

	taskID, err := c.submitTask(ctx, prompt, genW, genH)
	if err != nil {
		return nil, fmt.Errorf("submit task: %w", err)
	}

	resultURL, err := c.pollTask(ctx, taskID)
	if err != nil {
		return nil, fmt.Errorf("poll task: %w", err)
	}

	imgData, err := c.downloadImage(ctx, resultURL)
	if err != nil {
		return nil, fmt.Errorf("download image: %w", err)
	}

	return imgData, nil
}

// computeGenerationSize 根据目标尺寸和模型限制，计算适合 API 的生成尺寸。
// 保持目标比例，选择不超过模型最大边长的最大可用尺寸。
func (c *Client) computeGenerationSize(targetW, targetH int) (int, int) {
	maxSize := defaultMaxSize
	if m, ok := maxSizeByModel[strings.ToLower(c.model)]; ok {
		maxSize = m
	}

	ratio := float64(targetW) / float64(targetH)

	var genW, genH int
	if ratio >= 1 {
		genW = maxSize
		genH = int(float64(maxSize) / ratio)
	} else {
		genH = maxSize
		genW = int(float64(maxSize) * ratio)
	}

	if genW < 120 {
		genW = 120
	}
	if genH < 120 {
		genH = 120
	}

	return genW, genH
}

func (c *Client) submitTask(ctx context.Context, prompt string, width, height int) (string, error) {
	params := map[string]string{
		"width":  strconv.Itoa(width),
		"height": strconv.Itoa(height),
		"prompt": prompt,
	}
	if c.negativePrompt != "" {
		params["negativePrompt"] = c.negativePrompt
	}
	if c.model != "" {
		params["model"] = c.model
	}
	// 固定生成 1 张
	params["n"] = "1"
	// 随机 seed
	params["seed"] = "-1"

	payload := submitRequest{
		TemplateID:   c.templateID,
		ClientUserID: c.clientUserID,
		Parameters:   params,
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return "", fmt.Errorf("marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.apiHost+"/api/frwapi/v1/tasks", bytes.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Api-Key", c.apiKey)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("http request: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("read response: %w", err)
	}

	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("submit returned %d: %s", resp.StatusCode, string(respBody))
	}

	var result submitResponse
	if err := json.Unmarshal(respBody, &result); err != nil {
		return "", fmt.Errorf("parse response: %w", err)
	}

	if !result.Success {
		return "", fmt.Errorf("submit failed: %s", string(respBody))
	}

	if result.Data.TaskID == "" {
		return "", fmt.Errorf("submit response missing taskId")
	}

	return result.Data.TaskID, nil
}

func (c *Client) pollTask(ctx context.Context, taskID string) (string, error) {
	deadline := time.Now().Add(c.maxPoll)

	for {
		if time.Now().After(deadline) {
			return "", fmt.Errorf("poll timeout for task %s", taskID)
		}

		req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.apiHost+"/api/frwapi/v1/tasks/"+taskID, nil)
		if err != nil {
			return "", fmt.Errorf("create request: %w", err)
		}
		req.Header.Set("X-Api-Key", c.apiKey)

		resp, err := c.httpClient.Do(req)
		if err != nil {
			return "", fmt.Errorf("http request: %w", err)
		}

		respBody, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			return "", fmt.Errorf("read response: %w", err)
		}

		if resp.StatusCode != http.StatusOK {
			return "", fmt.Errorf("query returned %d: %s", resp.StatusCode, string(respBody))
		}

		var result queryResponse
		if err := json.Unmarshal(respBody, &result); err != nil {
			return "", fmt.Errorf("parse response: %w", err)
		}

		if !result.Success {
			return "", fmt.Errorf("query failed: %s", string(respBody))
		}

		switch result.Data.Status {
		case "completed":
			if len(result.Data.Results) == 0 {
				return "", fmt.Errorf("task completed but no results")
			}
			return result.Data.Results[0].URL, nil
		case "failed":
			msg := result.Data.ErrorMessage
			if msg == "" {
				msg = "unknown error"
			}
			return "", fmt.Errorf("task failed: %s", msg)
		case "pending", "processing":
			// continue polling
		default:
			return "", fmt.Errorf("unknown task status: %s", result.Data.Status)
		}

		select {
		case <-ctx.Done():
			return "", ctx.Err()
		case <-time.After(c.pollInterval):
		}
	}
}

func (c *Client) downloadImage(ctx context.Context, url string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("http request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("download returned %d", resp.StatusCode)
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read body: %w", err)
	}
	return data, nil
}

type submitRequest struct {
	TemplateID   string            `json:"templateId"`
	ClientUserID string            `json:"clientUserId"`
	Parameters   map[string]string `json:"parameters"`
}

type submitResponse struct {
	Success bool `json:"success"`
	Data    struct {
		TaskID string `json:"taskId"`
	} `json:"data"`
}

type queryResponse struct {
	Success bool `json:"success"`
	Data    struct {
		TaskID       string `json:"taskId"`
		Status       string `json:"status"`
		Results      []struct {
			URL string `json:"url"`
		} `json:"results"`
		ErrorMessage string `json:"errorMessage"`
	} `json:"data"`
}
