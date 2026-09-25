package handler

import (
	"bytes"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

// Os casos abaixo são barrados antes da chamada à OpenAI, então não precisam de
// banco nem de chave.

// Início de um arquivo WebM (cabeçalho EBML), como o que o Chrome grava.
var webmHeader = []byte("\x1A\x45\xDF\xA3\x9f\x42\x86\x81\x01")

func newFoodAudioRequest(t *testing.T, field string, content []byte) *http.Request {
	t.Helper()

	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	part, err := w.CreateFormFile(field, "audio.webm")
	if err != nil {
		t.Fatalf("CreateFormFile: %v", err)
	}
	_, _ = part.Write(content)
	_ = w.Close()

	req := httptest.NewRequest(http.MethodPost, "/api/ai/food/transcribe", &buf)
	req.Header.Set("Content-Type", w.FormDataContentType())
	return req
}

func runFoodTranscribe(req *http.Request) *httptest.ResponseRecorder {
	gin.SetMode(gin.TestMode)
	rec := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(rec)
	ctx.Request = req
	FoodTranscribeHandler(ctx)
	return rec
}

func TestFoodTranscribeHandlerRejectsMissingAudio(t *testing.T) {
	rec := runFoodTranscribe(newFoodAudioRequest(t, "file", webmHeader))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, esperava 400: %s", rec.Code, rec.Body)
	}
}

func TestFoodTranscribeHandlerRejectsNonAudio(t *testing.T) {
	rec := runFoodTranscribe(newFoodAudioRequest(t, "audio", []byte("isto não é um áudio")))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, esperava 400: %s", rec.Code, rec.Body)
	}
}

func TestFoodTranscribeHandlerRejectsOversizedBody(t *testing.T) {
	big := make([]byte, foodAudioMaxBytes+1024)
	copy(big, webmHeader)
	rec := runFoodTranscribe(newFoodAudioRequest(t, "audio", big))
	if rec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("status = %d, esperava 413: %s", rec.Code, rec.Body)
	}
}

func TestDetectFoodAudioExtension(t *testing.T) {
	cases := []struct {
		name string
		data []byte
		ext  string
		ok   bool
	}{
		{"webm do Chrome", webmHeader, ".webm", true},
		{"ogg do Firefox", []byte("OggS\x00\x02\x00\x00\x00\x00"), ".ogg", true},
		{"mp4 com marca mp41", []byte("\x00\x00\x00\x18ftypmp41\x00\x00\x00\x00mp41isom"), ".mp4", true},
		{"mp4 do Safari com marca M4A", []byte("\x00\x00\x00\x14ftypM4A \x00\x00\x00\x00M4A "), ".mp4", true},
		{"mp3 com ID3", []byte("ID3\x04\x00\x00\x00\x00\x00\x00"), ".mp3", true},
		{"wav", []byte("RIFF\x24\x00\x00\x00WAVEfmt "), ".wav", true},
		{"jpeg", []byte("\xff\xd8\xff\xe0\x00\x10JFIF"), "", false},
		{"texto", []byte("arroz e feijão"), "", false},
	}

	for _, c := range cases {
		ext, ok := detectFoodAudioExtension(c.data)
		if ext != c.ext || ok != c.ok {
			t.Errorf("%s: got (%q, %v), esperava (%q, %v)", c.name, ext, ok, c.ext, c.ok)
		}
	}
}

func runFoodText(t *testing.T, body string) *httptest.ResponseRecorder {
	t.Helper()
	gin.SetMode(gin.TestMode)
	rec := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(rec)
	ctx.Request = httptest.NewRequest(http.MethodPost, "/api/ai/food/text", strings.NewReader(body))
	ctx.Request.Header.Set("Content-Type", "application/json")
	FoodTextHandler(ctx)
	return rec
}

func TestFoodTextHandlerRejectsInvalidText(t *testing.T) {
	cases := map[string]string{
		"payload inválido": `{"text":`,
		"texto vazio":      `{"text":"   "}`,
		"texto longo":      `{"text":"` + strings.Repeat("a", foodTextMaxLength+1) + `"}`,
	}
	for name, body := range cases {
		if rec := runFoodText(t, body); rec.Code != http.StatusBadRequest {
			t.Errorf("%s: status = %d, esperava 400: %s", name, rec.Code, rec.Body)
		}
	}
}
