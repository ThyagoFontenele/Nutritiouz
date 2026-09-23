package handler

import (
	"bytes"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

// Os casos abaixo são barrados antes da chamada à OpenAI, então não precisam de
// banco nem de chave.

// Início de um arquivo WebM (cabeçalho EBML), como o que o Chrome grava.
var webmHeader = []byte("\x1A\x45\xDF\xA3\x9f\x42\x86\x81\x01")

func newFoodVoiceRequest(t *testing.T, field string, content []byte) *http.Request {
	t.Helper()

	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	part, err := w.CreateFormFile(field, "audio.webm")
	if err != nil {
		t.Fatalf("CreateFormFile: %v", err)
	}
	_, _ = part.Write(content)
	_ = w.Close()

	req := httptest.NewRequest(http.MethodPost, "/api/ai/food/voice", &buf)
	req.Header.Set("Content-Type", w.FormDataContentType())
	return req
}

func runFoodVoice(req *http.Request) *httptest.ResponseRecorder {
	gin.SetMode(gin.TestMode)
	rec := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(rec)
	ctx.Request = req
	FoodVoiceHandler(ctx)
	return rec
}

func TestFoodVoiceHandlerRejectsMissingAudio(t *testing.T) {
	rec := runFoodVoice(newFoodVoiceRequest(t, "file", webmHeader))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, esperava 400: %s", rec.Code, rec.Body)
	}
}

func TestFoodVoiceHandlerRejectsNonAudio(t *testing.T) {
	rec := runFoodVoice(newFoodVoiceRequest(t, "audio", []byte("isto não é um áudio")))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, esperava 400: %s", rec.Code, rec.Body)
	}
}

func TestFoodVoiceHandlerRejectsOversizedBody(t *testing.T) {
	big := make([]byte, foodVoiceMaxBytes+1024)
	copy(big, webmHeader)
	rec := runFoodVoice(newFoodVoiceRequest(t, "audio", big))
	if rec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("status = %d, esperava 413: %s", rec.Code, rec.Body)
	}
}

func TestDetectFoodVoiceExtension(t *testing.T) {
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
		ext, ok := detectFoodVoiceExtension(c.data)
		if ext != c.ext || ok != c.ok {
			t.Errorf("%s: got (%q, %v), esperava (%q, %v)", c.name, ext, ok, c.ext, c.ok)
		}
	}
}
