package handler

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/ThyagoFontenele/Nutritiouz/ai"
	"github.com/ThyagoFontenele/Nutritiouz/schemas"
	"github.com/gin-gonic/gin"
)

const (
	// O front corta a gravação em 60s; em opus/AAC isso fica abaixo de 1 MB.
	foodAudioMaxBytes = 5 << 20
	// Mesmo limite do campo de texto no front.
	foodTextMaxLength = 1000
	// Transcrição e extração são chamadas separadas, cada uma com o próprio limite.
	foodTextTimeout = 30 * time.Second
)

// Formatos que o MediaRecorder dos navegadores gera (e alguns comuns de
// arquivo), pelo tipo detectado nos bytes. A extensão é o que a OpenAI usa
// para reconhecer o áudio.
var foodAudioExtensions = map[string]string{
	"video/webm":      ".webm",
	"audio/webm":      ".webm",
	"application/ogg": ".ogg",
	"audio/ogg":       ".ogg",
	"video/mp4":       ".mp4",
	"audio/mp4":       ".mp4",
	"audio/mpeg":      ".mp3",
	"audio/wave":      ".wav",
}

// FoodTranscribeResponse é o texto transcrito do áudio.
type FoodTranscribeResponse struct {
	Text string `json:"text"`
}

// FoodTextRequest é a descrição do que o paciente comeu, digitada ou ditada.
type FoodTextRequest struct {
	Text string `json:"text"`
}

// FoodTranscribeHandler recebe um áudio (multipart, campo "audio") e devolve
// só a transcrição. O front coloca o texto no campo de descrição, onde o
// usuário ainda pode corrigir antes de mandar para POST /ai/food/text.
func FoodTranscribeHandler(ctx *gin.Context) {
	audio, ext, status, msg := readFoodAudio(ctx)
	if status != 0 {
		sendError(ctx, status, msg)
		return
	}

	client := ai.NewClientWithTimeout("gpt-4o-mini-transcribe", foodTextTimeout)
	text, err := ai.Retry(ctx, 2, func() (string, error) {
		return client.Transcribe(ctx, audio, "audio"+ext, ai.FoodTranscriptionPrompt)
	})
	if err != nil {
		logger.Errorf("ai food transcribe: %v", err)
		sendError(ctx, http.StatusInternalServerError, "AI service unavailable")
		return
	}

	text = strings.TrimSpace(text)
	if text == "" {
		sendError(ctx, http.StatusUnprocessableEntity, "Não entendemos o áudio. Tente de novo.")
		return
	}

	sendSuccess(ctx, FoodTranscribeResponse{Text: text})
}

// FoodTextHandler recebe a descrição do que o paciente comeu e devolve a
// estimativa da IA para cada alimento citado, no mesmo formato do registro por
// foto. Como na foto, a análise fica num rascunho e só entra no histórico de
// IA se o usuário salvar o resultado, via POST /meal/food/batch/new.
func FoodTextHandler(ctx *gin.Context) {
	var request FoodTextRequest
	if err := ctx.ShouldBindJSON(&request); err != nil {
		sendError(ctx, http.StatusBadRequest, "invalid payload")
		return
	}

	text := strings.TrimSpace(request.Text)
	if text == "" {
		sendError(ctx, http.StatusBadRequest, "Descreva o que você comeu.")
		return
	}
	if utf8.RuneCountInString(text) > foodTextMaxLength {
		sendError(ctx, http.StatusBadRequest, "A descrição é muito longa. O limite é 1000 caracteres.")
		return
	}

	client := ai.NewClientWithTimeout(ai.ChatModel, foodTextTimeout)
	messages := ai.BuildMessagesFoodText(text)

	result, err := ai.Retry(ctx, 2, func() (string, error) {
		return client.CallWithMaxTokens(ctx, messages, 800)
	})
	if err != nil {
		logger.Errorf("ai food text: %v", err)
		sendError(ctx, http.StatusInternalServerError, "AI service unavailable")
		return
	}

	var out foodPhotoAIOutput
	if err := json.Unmarshal([]byte(result), &out); err != nil {
		sendError(ctx, http.StatusInternalServerError, "Invalid AI response format")
		return
	}

	// Mesmas regras da foto: nome obrigatório, peso > 0, macros >= 0.
	response, ok := normalizeFoodPhotoOutput(out)
	if !ok {
		sendError(ctx, http.StatusUnprocessableEntity, "Não identificamos alimentos na descrição. Tente descrever de outro jeito.")
		return
	}

	response.DraftID = saveAIDraft(GetAuthedUser(ctx).ID, schemas.AIHistoryFoodText, map[string]any{"text": text}, response,
		aiMetricsColumns("food-text", client.Metrics()))

	sendSuccess(ctx, response)
}

// readFoodAudio lê e valida o áudio do request e devolve os bytes com a
// extensão do formato. Um status diferente de zero indica erro, com a
// mensagem para o usuário.
func readFoodAudio(ctx *gin.Context) ([]byte, string, int, string) {
	ctx.Request.Body = http.MaxBytesReader(ctx.Writer, ctx.Request.Body, foodAudioMaxBytes)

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

	ext, ok := detectFoodAudioExtension(data)
	if !ok {
		return nil, "", http.StatusBadRequest, "Formato de áudio não suportado."
	}

	return data, ext, 0, ""
}

// detectFoodAudioExtension identifica o formato pelos bytes, não pelo
// Content-Type declarado pelo cliente.
func detectFoodAudioExtension(data []byte) (string, bool) {
	if ext, ok := foodAudioExtensions[http.DetectContentType(data)]; ok {
		return ext, true
	}
	// O sniffer do Go só reconhece MP4 com a marca "mp4*"; o Safari pode gravar
	// só com "M4A "/"iso*". Toda variante tem a caixa "ftyp" no início.
	if len(data) >= 8 && bytes.Equal(data[4:8], []byte("ftyp")) {
		return ".mp4", true
	}
	return "", false
}
