package handler

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/ThyagoFontenele/Nutritiouz/ai"
	"github.com/gin-gonic/gin"
)

const (
	// O front corta a gravação em 60s; em opus/AAC isso fica abaixo de 1 MB.
	foodVoiceMaxBytes = 5 << 20
	// Transcrição e extração são duas chamadas, cada uma com o próprio limite.
	foodVoiceTimeout = 30 * time.Second
)

// Formatos que o MediaRecorder dos navegadores gera (e alguns comuns de
// arquivo), pelo tipo detectado nos bytes. A extensão é o que a OpenAI usa
// para reconhecer o áudio.
var foodVoiceExtensions = map[string]string{
	"video/webm":      ".webm",
	"audio/webm":      ".webm",
	"application/ogg": ".ogg",
	"audio/ogg":       ".ogg",
	"video/mp4":       ".mp4",
	"audio/mp4":       ".mp4",
	"audio/mpeg":      ".mp3",
	"audio/wave":      ".wav",
}

// FoodVoiceResponse traz o que foi entendido do áudio e cada alimento falado.
type FoodVoiceResponse struct {
	Transcription string          `json:"transcription"`
	Foods         []FoodPhotoFood `json:"foods"`
	Explanation   string          `json:"explanation"`
}

// FoodVoiceHandler recebe um áudio (multipart, campo "audio") em que o
// paciente descreve o que comeu, transcreve e devolve a estimativa da IA para
// cada alimento falado. Nada é persistido; o registro na refeição é feito
// depois, pelo usuário, via POST /meal/food/batch/new.
func FoodVoiceHandler(ctx *gin.Context) {
	audio, ext, status, msg := readFoodVoice(ctx)
	if status != 0 {
		sendError(ctx, status, msg)
		return
	}

	transcriber := ai.NewClientWithTimeout("gpt-4o-mini-transcribe", foodVoiceTimeout)
	transcription, err := ai.Retry(ctx, 2, func() (string, error) {
		return transcriber.Transcribe(ctx, audio, "audio"+ext, ai.FoodVoiceTranscriptionPrompt)
	})
	if err != nil {
		logger.Errorf("ai food voice transcription: %v", err)
		sendError(ctx, http.StatusInternalServerError, "AI service unavailable")
		return
	}

	transcription = strings.TrimSpace(transcription)
	if transcription == "" {
		sendError(ctx, http.StatusUnprocessableEntity, "Não entendemos o áudio. Tente de novo.")
		return
	}

	client := ai.NewClientWithTimeout("gpt-4.1-mini", foodVoiceTimeout)
	messages := ai.BuildMessagesFoodVoice(transcription)

	result, err := ai.Retry(ctx, 2, func() (string, error) {
		return client.CallWithMaxTokens(ctx, messages, 800)
	})
	if err != nil {
		logger.Errorf("ai food voice: %v", err)
		sendError(ctx, http.StatusInternalServerError, "AI service unavailable")
		return
	}

	var out foodPhotoAIOutput
	if err := json.Unmarshal([]byte(result), &out); err != nil {
		sendError(ctx, http.StatusInternalServerError, "Invalid AI response format")
		return
	}

	// Mesmas regras da foto: nome obrigatório, peso > 0, macros >= 0.
	foods, ok := normalizeFoodPhotoOutput(out)
	if !ok {
		sendError(ctx, http.StatusUnprocessableEntity, "Não identificamos alimentos no que você falou. Tente de novo.")
		return
	}

	sendSuccess(ctx, FoodVoiceResponse{
		Transcription: transcription,
		Foods:         foods.Foods,
		Explanation:   foods.Explanation,
	})
}

// readFoodVoice lê e valida o áudio do request e devolve os bytes com a
// extensão do formato. Um status diferente de zero indica erro, com a
// mensagem para o usuário.
func readFoodVoice(ctx *gin.Context) ([]byte, string, int, string) {
	ctx.Request.Body = http.MaxBytesReader(ctx.Writer, ctx.Request.Body, foodVoiceMaxBytes)

	fileHeader, err := ctx.FormFile("audio")
	if err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			return nil, "", http.StatusRequestEntityTooLarge, "O áudio é muito grande. O limite é 5 MB."
		}
		return nil, "", http.StatusBadRequest, "Envie o áudio no campo \"audio\"."
	}

	file, err := fileHeader.Open()
	if err != nil {
		return nil, "", http.StatusBadRequest, "Não foi possível ler o áudio."
	}
	defer file.Close()

	data, err := io.ReadAll(file)
	if err != nil || len(data) == 0 {
		return nil, "", http.StatusBadRequest, "Não foi possível ler o áudio."
	}

	ext, ok := detectFoodVoiceExtension(data)
	if !ok {
		return nil, "", http.StatusBadRequest, "Formato de áudio não suportado."
	}

	return data, ext, 0, ""
}

// detectFoodVoiceExtension identifica o formato pelos bytes, não pelo
// Content-Type declarado pelo cliente.
func detectFoodVoiceExtension(data []byte) (string, bool) {
	if ext, ok := foodVoiceExtensions[http.DetectContentType(data)]; ok {
		return ext, true
	}
	// O sniffer do Go só reconhece MP4 com a marca "mp4*"; o Safari pode gravar
	// só com "M4A "/"iso*". Toda variante tem a caixa "ftyp" no início.
	if len(data) >= 8 && bytes.Equal(data[4:8], []byte("ftyp")) {
		return ".mp4", true
	}
	return "", false
}
