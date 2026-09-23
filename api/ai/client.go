package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

const openAIURL = "https://api.openai.com/v1/chat/completions"

// maxErrorBody limita quanto do corpo de erro da OpenAI é lido/logado.
const maxErrorBody = 2 << 10 // 2 KiB

type Client struct {
	apiKey  string
	baseURL string
	client  *http.Client
	model   string
	timeout time.Duration
}

func NewClient(model string) *Client {
	return NewClientWithTimeout(model, 15*time.Second)
}

// NewClientWithTimeout permite um timeout maior para chamadas mais lentas,
// como as de visão (imagem), que costumam passar dos 15s padrão.
func NewClientWithTimeout(model string, timeout time.Duration) *Client {
	return &Client{
		apiKey:  os.Getenv("OPENAI_KEY"),
		baseURL: openAIURL,
		model:   model,
		timeout: timeout,
		client: &http.Client{
			Timeout: timeout,
		},
	}
}

// Message é uma mensagem do chat. Content é uma string nas mensagens de texto
// ou um []ContentPart nas multimodais (texto + imagem).
type Message struct {
	Role    string `json:"role"`
	Content any    `json:"content"`
}

// ContentPart é um trecho de uma mensagem multimodal: "text" ou "image_url".
type ContentPart struct {
	Type     string    `json:"type"`
	Text     string    `json:"text,omitempty"`
	ImageURL *ImageURL `json:"image_url,omitempty"`
}

// ImageURL aceita uma URL pública ou um data URL (data:image/jpeg;base64,...).
type ImageURL struct {
	URL    string `json:"url"`
	Detail string `json:"detail,omitempty"`
}

func TextPart(text string) ContentPart {
	return ContentPart{Type: "text", Text: text}
}

func ImagePart(url string) ContentPart {
	return ContentPart{Type: "image_url", ImageURL: &ImageURL{URL: url}}
}

type ResponseFormat struct {
	Type string `json:"type"`
}

type ChatRequest struct {
	Model          string          `json:"model"`
	Messages       []Message       `json:"messages"`
	Temperature    float32         `json:"temperature"`
	MaxTokens      int             `json:"max_tokens"`
	ResponseFormat *ResponseFormat `json:"response_format,omitempty"`
}

type ChatResponse struct {
	Choices []struct {
		Message struct {
			Role    string `json:"role"`
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
}

// APIError carrega o status HTTP e o corpo de uma chamada malsucedida à OpenAI.
type APIError struct {
	StatusCode int
	Body       string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("openai api error: status %d: %s", e.StatusCode, e.Body)
}

// Retryable informa se faz sentido retentar a requisição: apenas rate limit
// (429) e erros de servidor (5xx). Erros 4xx (payload/auth inválidos) são
// definitivos e não devem ser retentados.
func (e *APIError) Retryable() bool {
	return e.StatusCode == http.StatusTooManyRequests || e.StatusCode >= 500
}

func (c *Client) Call(ctx context.Context, messages []Message) (string, error) {
	return c.CallWithMaxTokens(ctx, messages, 400)
}

func (c *Client) CallWithMaxTokens(ctx context.Context, messages []Message, maxTokens int) (string, error) {
	reqBody := ChatRequest{
		Model:          c.model,
		Messages:       messages,
		Temperature:    0.2,
		MaxTokens:      maxTokens,
		ResponseFormat: &ResponseFormat{Type: "json_object"},
	}

	body, _ := json.Marshal(reqBody)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL, bytes.NewBuffer(body))
	if err != nil {
		return "", err
	}

	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		errBody, _ := io.ReadAll(io.LimitReader(resp.Body, maxErrorBody))
		return "", &APIError{StatusCode: resp.StatusCode, Body: string(errBody)}
	}

	var response ChatResponse
	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return "", err
	}

	if len(response.Choices) == 0 {
		return "", errors.New("empty response from GPT")
	}

	return response.Choices[0].Message.Content, nil
}
