package ai

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// newTestClient aponta o cliente para um servidor local que grava o corpo
// recebido e responde como a OpenAI.
func newTestClient(t *testing.T, reply string) (*Client, *[]byte) {
	t.Helper()

	var body []byte
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ = io.ReadAll(r.Body)
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []map[string]any{
				{"message": map[string]any{"role": "assistant", "content": reply}},
			},
		})
	}))
	t.Cleanup(srv.Close)

	c := NewClientWithTimeout("test-model", 5*time.Second)
	c.baseURL = srv.URL
	return c, &body
}

func TestCallSendsTextContentAsString(t *testing.T) {
	c, body := newTestClient(t, `{"ok":true}`)

	got, err := c.Call(context.Background(), []Message{{Role: "user", Content: "olá"}})
	if err != nil {
		t.Fatalf("Call: %v", err)
	}
	if got != `{"ok":true}` {
		t.Fatalf("resposta = %q", got)
	}

	var req struct {
		Messages []struct {
			Content any `json:"content"`
		} `json:"messages"`
	}
	if err := json.Unmarshal(*body, &req); err != nil {
		t.Fatalf("corpo inválido: %v", err)
	}
	if s, ok := req.Messages[0].Content.(string); !ok || s != "olá" {
		t.Fatalf("content = %#v, esperava a string \"olá\"", req.Messages[0].Content)
	}
}

// O gpt-6-luna recusa max_tokens; o limite vai em max_completion_tokens, com o
// raciocínio desligado para não consumir esse limite.
func TestCallSendsReasoningModelParams(t *testing.T) {
	c, body := newTestClient(t, `{"ok":true}`)

	if _, err := c.CallWithMaxTokens(context.Background(), []Message{{Role: "user", Content: "olá"}}, 800); err != nil {
		t.Fatalf("CallWithMaxTokens: %v", err)
	}

	var req map[string]any
	if err := json.Unmarshal(*body, &req); err != nil {
		t.Fatalf("corpo inválido: %v", err)
	}
	if _, ok := req["max_tokens"]; ok {
		t.Fatal("max_tokens não deve ser enviado")
	}
	if req["max_completion_tokens"] != float64(800) {
		t.Fatalf("max_completion_tokens = %v, esperava 800", req["max_completion_tokens"])
	}
	if req["reasoning_effort"] != "none" {
		t.Fatalf("reasoning_effort = %v, esperava \"none\"", req["reasoning_effort"])
	}
}

// Com raciocínio ligado o gpt-6-luna recusa temperature diferente de 1, então
// o campo não vai; sem raciocínio, vai 0.2.
func TestCallWithReasoningOmitsTemperature(t *testing.T) {
	c, body := newTestClient(t, `{"ok":true}`)

	if _, err := c.CallWithReasoning(context.Background(), []Message{{Role: "user", Content: "olá"}}, 2000, "low"); err != nil {
		t.Fatalf("CallWithReasoning: %v", err)
	}
	var req map[string]any
	if err := json.Unmarshal(*body, &req); err != nil {
		t.Fatalf("corpo inválido: %v", err)
	}
	if _, ok := req["temperature"]; ok {
		t.Fatalf("temperature não deve ir com raciocínio ligado, veio %v", req["temperature"])
	}
	if req["reasoning_effort"] != "low" {
		t.Fatalf("reasoning_effort = %v, esperava \"low\"", req["reasoning_effort"])
	}

	if _, err := c.Call(context.Background(), []Message{{Role: "user", Content: "olá"}}); err != nil {
		t.Fatalf("Call: %v", err)
	}
	if err := json.Unmarshal(*body, &req); err != nil {
		t.Fatalf("corpo inválido: %v", err)
	}
	if temp, ok := req["temperature"].(float64); !ok || temp < 0.19 || temp > 0.21 {
		t.Fatalf("temperature = %v, esperava 0.2", req["temperature"])
	}
}

// Quando o limite acaba (por exemplo, consumido pelo raciocínio), a OpenAI
// devolve finish_reason "length" e conteúdo vazio ou cortado: vira erro, e
// Retry não insiste.
func TestCallReturnsTruncatedError(t *testing.T) {
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []map[string]any{
				{"message": map[string]any{"role": "assistant", "content": ""}, "finish_reason": "length"},
			},
		})
	}))
	t.Cleanup(srv.Close)

	c := NewClientWithTimeout("test-model", 5*time.Second)
	c.baseURL = srv.URL

	_, err := Retry(context.Background(), 3, func() (string, error) {
		return c.Call(context.Background(), []Message{{Role: "user", Content: "olá"}})
	})
	if !errors.Is(err, ErrResponseTruncated) {
		t.Fatalf("esperava ErrResponseTruncated, veio %v", err)
	}
	if calls != 1 {
		t.Fatalf("Retry não deveria retentar resposta cortada, fez %d chamadas", calls)
	}
}

func TestBuildMessagesFoodPhotoSendsImagePart(t *testing.T) {
	c, body := newTestClient(t, `{"is_food":true}`)

	const dataURL = "data:image/jpeg;base64,AAAA"
	if _, err := c.Call(context.Background(), BuildMessagesFoodPhoto(dataURL)); err != nil {
		t.Fatalf("Call: %v", err)
	}

	var req struct {
		Messages []struct {
			Role    string          `json:"role"`
			Content json.RawMessage `json:"content"`
		} `json:"messages"`
	}
	if err := json.Unmarshal(*body, &req); err != nil {
		t.Fatalf("corpo inválido: %v", err)
	}
	if len(req.Messages) != 2 || req.Messages[1].Role != "user" {
		t.Fatalf("mensagens inesperadas: %s", *body)
	}

	var parts []ContentPart
	if err := json.Unmarshal(req.Messages[1].Content, &parts); err != nil {
		t.Fatalf("content do usuário não é um array de partes: %s", req.Messages[1].Content)
	}
	if len(parts) != 2 || parts[0].Type != "text" || parts[1].Type != "image_url" {
		t.Fatalf("partes inesperadas: %+v", parts)
	}
	if parts[1].ImageURL == nil || parts[1].ImageURL.URL != dataURL {
		t.Fatalf("image_url = %+v, esperava %q", parts[1].ImageURL, dataURL)
	}
}

func TestTranscribeSendsMultipartAndReturnsText(t *testing.T) {
	var fields map[string]string
	var filename string
	var audio []byte
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseMultipartForm(1 << 20); err != nil {
			t.Errorf("ParseMultipartForm: %v", err)
		}
		fields = map[string]string{}
		for name, values := range r.MultipartForm.Value {
			fields[name] = values[0]
		}
		file, header, err := r.FormFile("file")
		if err != nil {
			t.Errorf("FormFile: %v", err)
		} else {
			filename = header.Filename
			audio, _ = io.ReadAll(file)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"text":"almocei arroz 100g"}`))
	}))
	t.Cleanup(srv.Close)

	c := NewClientWithTimeout("transcribe-model", 5*time.Second)
	c.transcriptionURL = srv.URL

	got, err := c.Transcribe(context.Background(), []byte("audio-bytes"), "audio.webm", "vocabulário")
	if err != nil {
		t.Fatalf("Transcribe: %v", err)
	}
	if got != "almocei arroz 100g" {
		t.Fatalf("texto = %q", got)
	}
	if filename != "audio.webm" || string(audio) != "audio-bytes" {
		t.Fatalf("arquivo inesperado: %q (%q)", filename, audio)
	}
	if fields["model"] != "transcribe-model" || fields["language"] != "pt" || fields["prompt"] != "vocabulário" {
		t.Fatalf("campos inesperados: %+v", fields)
	}
}

func TestTranscribeReturnsAPIErrorOnClientError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, `{"error":"invalid file format"}`, http.StatusBadRequest)
	}))
	t.Cleanup(srv.Close)

	c := NewClientWithTimeout("transcribe-model", 5*time.Second)
	c.transcriptionURL = srv.URL

	_, err := c.Transcribe(context.Background(), []byte("x"), "audio.webm", "")
	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusBadRequest || apiErr.Retryable() {
		t.Fatalf("err = %v, esperava APIError 400 não retentável", err)
	}
}

// As métricas somam as tentativas: tokens cobrados, modelo que respondeu e
// número de chamadas, com a versão dos prompts.
func TestClientMetricsAccumulateAcrossAttempts(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"model": "gpt-6-luna-2026-11-01",
			"usage": map[string]any{
				"prompt_tokens":             100,
				"completion_tokens":         40,
				"completion_tokens_details": map[string]any{"reasoning_tokens": 10},
			},
			"choices": []map[string]any{
				{"message": map[string]any{"role": "assistant", "content": `{"ok":true}`}},
			},
		})
	}))
	defer srv.Close()

	c := NewClientWithTimeout("gpt-6-luna", 5*time.Second)
	c.baseURL = srv.URL

	if m := c.Metrics(); m.Attempts != 0 || m.Model != "gpt-6-luna" {
		t.Fatalf("antes de chamar: %+v", m)
	}
	for i := 0; i < 2; i++ {
		if _, err := c.Call(context.Background(), []Message{{Role: "user", Content: "x"}}); err != nil {
			t.Fatalf("Call: %v", err)
		}
	}

	m := c.Metrics()
	if m.Attempts != 2 || m.InputTokens != 200 || m.OutputTokens != 80 || m.ReasoningTokens != 20 {
		t.Fatalf("métricas = %+v", m)
	}
	if m.Model != "gpt-6-luna-2026-11-01" || m.PromptVersion != PromptVersion || m.Latency <= 0 {
		t.Fatalf("modelo/versão/latência = %+v", m)
	}
}
