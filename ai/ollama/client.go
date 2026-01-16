package ollama

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/ultimate-recon/usr/internal/config"
	"github.com/ultimate-recon/usr/internal/logger"
)

// Client handles communication with Ollama API
type Client struct {
	config     *config.Config
	logger     *logger.Logger
	httpClient *http.Client
	endpoint   string
	model      string
}

// Request represents an Ollama API request
type Request struct {
	Model       string    `json:"model"`
	Prompt      string    `json:"prompt"`
	Stream      bool      `json:"stream,omitempty"`
	Options     *Options  `json:"options,omitempty"`
}

// Options for Ollama API
type Options struct {
	Temperature float64 `json:"temperature,omitempty"`
	MaxTokens   int     `json:"num_predict,omitempty"`
	TopP        float64 `json:"top_p,omitempty"`
}

// Response represents an Ollama API response
type Response struct {
	Model              string `json:"model"`
	CreatedAt          string `json:"created_at"`
	Response           string `json:"response"`
	Done               bool   `json:"done"`
	Context            []int  `json:"context,omitempty"`
	TotalDuration      int64  `json:"total_duration,omitempty"`
	LoadDuration       int64  `json:"load_duration,omitempty"`
	PromptEvalCount    int    `json:"prompt_eval_count,omitempty"`
	PromptEvalDuration int64  `json:"prompt_eval_duration,omitempty"`
	EvalCount          int    `json:"eval_count,omitempty"`
	EvalDuration       int64  `json:"eval_duration,omitempty"`
}

// NewClient creates a new Ollama client
func NewClient(cfg *config.Config, log *logger.Logger) (*Client, error) {
	if !cfg.AI.Enabled {
		return nil, fmt.Errorf("AI is disabled in configuration")
	}

	client := &Client{
		config: cfg,
		logger: log,
		httpClient: &http.Client{
			Timeout: time.Duration(cfg.AI.Timeout) * time.Second,
		},
		endpoint: cfg.AI.Endpoint,
		model:    cfg.AI.Model,
	}

	// Test connection
	if err := client.Ping(context.Background()); err != nil {
		return nil, fmt.Errorf("failed to connect to Ollama: %w", err)
	}

	return client, nil
}

// Ping tests the connection to Ollama
func (c *Client) Ping(ctx context.Context) error {
	url := fmt.Sprintf("%s/api/tags", c.endpoint)
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("Ollama connection failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("Ollama returned status %d", resp.StatusCode)
	}

	return nil
}

// Generate sends a prompt to Ollama and returns the response
func (c *Client) Generate(ctx context.Context, prompt string) (string, error) {
	return c.GenerateWithOptions(ctx, prompt, nil)
}

// GenerateWithOptions sends a prompt with custom options
func (c *Client) GenerateWithOptions(ctx context.Context, prompt string, customOptions *Options) (string, error) {
	options := &Options{
		Temperature: c.config.AI.Temperature,
		MaxTokens:   c.config.AI.MaxTokens,
	}

	if customOptions != nil {
		if customOptions.Temperature > 0 {
			options.Temperature = customOptions.Temperature
		}
		if customOptions.MaxTokens > 0 {
			options.MaxTokens = customOptions.MaxTokens
		}
		if customOptions.TopP > 0 {
			options.TopP = customOptions.TopP
		}
	}

	request := Request{
		Model:   c.model,
		Prompt:  prompt,
		Stream:  false,
		Options: options,
	}

	url := fmt.Sprintf("%s/api/generate", c.endpoint)
	jsonData, err := json.Marshal(request)
	if err != nil {
		return "", fmt.Errorf("failed to marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return "", err
	}

	req.Header.Set("Content-Type", "application/json")

	c.logger.WithFields(map[string]interface{}{
		"model":  c.model,
		"prompt": prompt[:min(100, len(prompt))] + "...",
	}).Debug("Sending request to Ollama")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("Ollama returned status %d: %s", resp.StatusCode, string(body))
	}

	var ollamaResp Response
	if err := json.NewDecoder(resp.Body).Decode(&ollamaResp); err != nil {
		return "", fmt.Errorf("failed to decode response: %w", err)
	}

	if !ollamaResp.Done {
		return "", fmt.Errorf("response not complete")
	}

	c.logger.WithField("response_length", len(ollamaResp.Response)).Debug("Received response from Ollama")

	return ollamaResp.Response, nil
}

// GenerateStream sends a prompt and streams the response
func (c *Client) GenerateStream(ctx context.Context, prompt string, callback func(string) error) error {
	request := Request{
		Model:  c.model,
		Prompt: prompt,
		Stream: true,
		Options: &Options{
			Temperature: c.config.AI.Temperature,
			MaxTokens:   c.config.AI.MaxTokens,
		},
	}

	url := fmt.Sprintf("%s/api/generate", c.endpoint)
	jsonData, err := json.Marshal(request)
	if err != nil {
		return fmt.Errorf("failed to marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return err
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("Ollama returned status %d: %s", resp.StatusCode, string(body))
	}

	decoder := json.NewDecoder(resp.Body)
	for {
		var ollamaResp Response
		if err := decoder.Decode(&ollamaResp); err != nil {
			if err == io.EOF {
				break
			}
			return err
		}

		if ollamaResp.Response != "" {
			if err := callback(ollamaResp.Response); err != nil {
				return err
			}
		}

		if ollamaResp.Done {
			break
		}
	}

	return nil
}

// min returns the minimum of two integers
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
