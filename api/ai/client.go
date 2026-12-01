package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"time"
)

const openAIURL = "https://api.openai.com/v1/chat/completions"

// ChatModel é o modelo de todas as chamadas de texto e visão (Chat
// Completions). O gpt-4.1-mini, usado antes, sai da API em 14/01/2027.
const ChatModel = "gpt-6-luna"

// chatReasoningEffort desliga o raciocínio do gpt-6-luna, que por padrão é
// "medium". As tarefas são extrações curtas em JSON: raciocinar só aumenta a
// latência e gasta tokens de saída, que contam dentro de max_completion_tokens
// e poderiam cortar o JSON antes do fim. Com "none" o modelo também aceita
// temperature.
const chatReasoningEffort = "none"

const openAITranscriptionURL = "https://api.openai.com/v1/audio/transcriptions"

// maxErrorBody limita quanto do corpo de erro da OpenAI é lido/logado.
const maxErrorBody = 2 << 10 // 2 KiB

type Client struct {
	apiKey           string
	baseURL          string
	transcriptionURL string
	client           *http.Client
	model            string
	timeout          time.Duration

	// metrics acumula as chamadas de chat feitas por este cliente. Cada
	// operação cria o seu cliente e as retentativas são sequenciais, então não
	// há acesso concorrente.
	metrics Metrics
	started time.Time
}

// Metrics resume como a resposta de uma operação de IA foi obtida, somando as
// retentativas: o modelo que respondeu, a versão dos prompts, os tokens
// cobrados e o tempo desde a primeira tentativa até a última resposta. Vai
// para o histórico de IA, para que custo e latência possam ser reportados por
// operação.
type Metrics struct {
	Model           string
	PromptVersion   string
	InputTokens     int
	OutputTokens    int
	ReasoningTokens int
	Latency         time.Duration
	Attempts        int
}

// Metrics devolve o que este cliente acumulou. Sem nenhuma chamada, Attempts
// é zero e o modelo é o configurado.
func (c *Client) Metrics() Metrics {
	m := c.metrics
	if m.Model == "" {
		m.Model = c.model
	}
	m.PromptVersion = PromptVersion
	return m
}

func NewClient(model string) *Client {
	return NewClientWithTimeout(model, 15*time.Second)
}

// NewClientWithTimeout permite um timeout maior para chamadas mais lentas,
// como as de visão (imagem), que costumam passar dos 15s padrão.
func NewClientWithTimeout(model string, timeout time.Duration) *Client {
	return &Client{
		apiKey:           os.Getenv("OPENAI_KEY"),
		baseURL:          openAIURL,
		transcriptionURL: openAITranscriptionURL,
		model:            model,
		timeout:          timeout,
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

// ChatRequest usa max_completion_tokens: modelos com raciocínio, como o
// gpt-6-luna, recusam max_tokens com 400.
type ChatRequest struct {
	Model               string          `json:"model"`
	Messages            []Message       `json:"messages"`
	Temperature         *float32        `json:"temperature,omitempty"`
	MaxCompletionTokens int             `json:"max_completion_tokens"`
	ReasoningEffort     string          `json:"reasoning_effort,omitempty"`
	ResponseFormat      *ResponseFormat `json:"response_format,omitempty"`
}

type ChatResponse struct {
	// Model é a versão exata que respondeu (ex.: um snapshot datado), que pode
	// ser mais específica do que o nome pedido.
	Model   string `json:"model"`
	Usage   *Usage `json:"usage"`
	Choices []struct {
		Message struct {
			Role    string `json:"role"`
			Content string `json:"content"`
		} `json:"message"`
		FinishReason string `json:"finish_reason"`
	} `json:"choices"`
}

// Usage é a contagem de tokens que a OpenAI devolve em cada resposta. Os de
// raciocínio já estão dentro de CompletionTokens.
type Usage struct {
	PromptTokens            int `json:"prompt_tokens"`
	CompletionTokens        int `json:"completion_tokens"`
	CompletionTokensDetails struct {
		ReasoningTokens int `json:"reasoning_tokens"`
	} `json:"completion_tokens_details"`
}

// ErrResponseTruncated indica que a resposta bateu em max_completion_tokens
// antes de terminar. Com raciocínio ligado, os tokens de raciocínio contam
// nesse limite e podem consumi-lo todo, e o conteúdo chega vazio ou cortado.
// Retentar com o mesmo limite não resolve, então Retry não insiste.
var ErrResponseTruncated = errors.New("openai response truncated: max_completion_tokens reached")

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
	return c.CallWithReasoning(ctx, messages, maxTokens, chatReasoningEffort)
}

// CallWithReasoning permite ligar o raciocínio ("low", "medium"...) nas tarefas
// que dependem de conta, como a equivalência calórica. O raciocínio gasta
// tokens dentro de maxTokens, então o limite precisa sobrar para ele.
func (c *Client) CallWithReasoning(ctx context.Context, messages []Message, maxTokens int, effort string) (string, error) {
	reqBody := ChatRequest{
		Model:               c.model,
		Messages:            messages,
		MaxCompletionTokens: maxTokens,
		ReasoningEffort:     effort,
		ResponseFormat:      &ResponseFormat{Type: "json_object"},
	}
	// Com raciocínio ligado, o gpt-6-luna só aceita a temperature padrão (1)
	// e recusa qualquer outra com 400.
	if effort == "" || effort == "none" {
		temperature := float32(0.2)
		reqBody.Temperature = &temperature
	}

	body, _ := json.Marshal(reqBody)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL, bytes.NewBuffer(body))
	if err != nil {
		return "", err
	}

	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	req.Header.Set("Content-Type", "application/json")

	if c.metrics.Attempts == 0 {
		c.started = time.Now()
	}
	c.metrics.Attempts++
	defer func() { c.metrics.Latency = time.Since(c.started) }()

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

	// Uma tentativa cortada ou vazia também é cobrada, então entra na soma.
	if response.Model != "" {
		c.metrics.Model = response.Model
	}
	if u := response.Usage; u != nil {
		c.metrics.InputTokens += u.PromptTokens
		c.metrics.OutputTokens += u.CompletionTokens
		c.metrics.ReasoningTokens += u.CompletionTokensDetails.ReasoningTokens
	}

	if len(response.Choices) == 0 {
		return "", errors.New("empty response from GPT")
	}

	choice := response.Choices[0]
	if choice.FinishReason == "length" {
		return "", ErrResponseTruncated
	}
	if choice.Message.Content == "" {
		return "", errors.New("empty response from GPT")
	}

	return choice.Message.Content, nil
}

type transcriptionResponse struct {
	Text string `json:"text"`
}

// Transcribe envia um áudio para a transcrição da OpenAI e devolve o texto.
// filename precisa ter a extensão do formato (.webm, .mp4...): é por ela que a
// API reconhece o áudio. prompt é opcional e orienta o vocabulário esperado.
func (c *Client) Transcribe(ctx context.Context, audio []byte, filename, prompt string) (string, error) {
	var body bytes.Buffer
	w := multipart.NewWriter(&body)

	part, err := w.CreateFormFile("file", filename)
	if err != nil {
		return "", err
	}
	if _, err := part.Write(audio); err != nil {
		return "", err
	}

	fields := map[string]string{
		"model":           c.model,
		"language":        "pt",
		"response_format": "json",
	}
	if prompt != "" {
		fields["prompt"] = prompt
	}
	for name, value := range fields {
		if err := w.WriteField(name, value); err != nil {
			return "", err
		}
	}
	if err := w.Close(); err != nil {
		return "", err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.transcriptionURL, &body)
	if err != nil {
		return "", err
	}

	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	req.Header.Set("Content-Type", w.FormDataContentType())

	resp, err := c.client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		errBody, _ := io.ReadAll(io.LimitReader(resp.Body, maxErrorBody))
		return "", &APIError{StatusCode: resp.StatusCode, Body: string(errBody)}
	}

	var response transcriptionResponse
	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return "", err
	}

	return response.Text, nil
}
