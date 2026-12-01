package handler

import (
	"encoding/base64"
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
	// O front já reduz a foto para ~1024px em JPEG (algumas centenas de KB);
	// o limite só barra uploads que não passaram por ele.
	foodPhotoMaxBytes = 5 << 20
	// Chamadas de visão demoram bem mais que as de texto.
	foodPhotoTimeout = 45 * time.Second
	// Mesmo limite da coluna Food.name (nvarchar(256)).
	foodPhotoMaxNameLength = 256
	// O prompt pede no máximo 10; o corte aqui não depende de a IA obedecer.
	foodPhotoMaxItems = 10
)

// Formatos aceitos pela OpenAI que o navegador consegue gerar.
var foodPhotoMimeTypes = map[string]bool{
	"image/jpeg": true,
	"image/png":  true,
	"image/webp": true,
}

// foodPhotoAIItem é um alimento identificado na foto.
type foodPhotoAIItem struct {
	Name     string `json:"name"`
	Weight   int    `json:"weight"`
	Calories int    `json:"calories"`
	Protein  int    `json:"protein"`
	Carbs    int    `json:"carbs"`
	Fats     int    `json:"fats"`
}

// foodPhotoAIOutput é o JSON que o prompt de foto pede à IA.
type foodPhotoAIOutput struct {
	IsFood      bool              `json:"is_food"`
	Foods       []foodPhotoAIItem `json:"foods"`
	Explanation string            `json:"explanation"`
}

// FoodPhotoFood segue o formato de UserFood.
type FoodPhotoFood struct {
	Name     string `json:"name"`
	Weight   int    `json:"weight"`
	Calories int    `json:"calories"`
	Protein  int    `json:"protein"`
	Carbs    int    `json:"carbs"`
	Fats     int    `json:"fats"`
}

// FoodPhotoResponse traz cada alimento do prato separado, mais a explicação.
// DraftID identifica o rascunho que o app devolve ao salvar (aiDraftId em
// POST /meal/food/batch/new) para a análise entrar no histórico de IA; fica
// fora do que é gravado no rascunho, pois só existe depois de gravá-lo.
type FoodPhotoResponse struct {
	Foods       []FoodPhotoFood `json:"foods"`
	Explanation string          `json:"explanation"`
	DraftID     uint            `json:"draftId,omitempty"`
}

// FoodPhotoHandler recebe a foto de um prato (multipart, campo "image") e
// devolve a estimativa da IA para cada alimento identificado. A imagem não é
// guardada. A análise fica num rascunho e só entra no histórico de IA se o
// usuário salvar o resultado na refeição, via POST /meal/food/batch/new.
func FoodPhotoHandler(ctx *gin.Context) {
	imageURL, status, msg := readFoodPhoto(ctx)
	if status != 0 {
		sendError(ctx, status, msg)
		return
	}

	client := ai.NewClientWithTimeout(ai.ChatModel, foodPhotoTimeout)
	messages := ai.BuildMessagesFoodPhoto(imageURL)

	result, err := ai.Retry(ctx, 2, func() (string, error) {
		return client.CallWithMaxTokens(ctx, messages, 800)
	})
	if err != nil {
		logger.Errorf("ai food photo: %v", err)
		sendError(ctx, http.StatusInternalServerError, "AI service unavailable")
		return
	}

	var out foodPhotoAIOutput
	if err := json.Unmarshal([]byte(result), &out); err != nil {
		sendError(ctx, http.StatusInternalServerError, "Invalid AI response format")
		return
	}

	response, ok := normalizeFoodPhotoOutput(out)
	if !ok {
		sendError(ctx, http.StatusUnprocessableEntity, "Não identificamos um alimento na foto. Tente outra foto.")
		return
	}

	// A foto não é guardada, então a solicitação fica vazia.
	response.DraftID = saveAIDraft(GetAuthedUser(ctx).ID, schemas.AIHistoryFoodPhoto, map[string]any{}, response,
		aiMetricsColumns("food-photo", client.Metrics()))

	sendSuccess(ctx, response)
}

// readFoodPhoto lê e valida a imagem do request e a devolve como data URL.
// Um status diferente de zero indica erro, com a mensagem para o usuário.
func readFoodPhoto(ctx *gin.Context) (string, int, string) {
	ctx.Request.Body = http.MaxBytesReader(ctx.Writer, ctx.Request.Body, foodPhotoMaxBytes)

	fileHeader, err := ctx.FormFile("image")
	if err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			return "", http.StatusRequestEntityTooLarge, "A imagem é muito grande. O limite é 5 MB."
		}
		return "", http.StatusBadRequest, "Envie a foto no campo \"image\"."
	}

	file, err := fileHeader.Open()
	if err != nil {
		return "", http.StatusBadRequest, "Não foi possível ler a imagem."
	}
	defer file.Close()

	data, err := io.ReadAll(file)
	if err != nil || len(data) == 0 {
		return "", http.StatusBadRequest, "Não foi possível ler a imagem."
	}

	// O tipo vem dos bytes, não do Content-Type declarado pelo cliente.
	mime := http.DetectContentType(data)
	if !foodPhotoMimeTypes[mime] {
		return "", http.StatusBadRequest, "Formato de imagem não suportado. Use JPEG, PNG ou WebP."
	}

	return "data:" + mime + ";base64," + base64.StdEncoding.EncodeToString(data), 0, ""
}

// normalizeFoodPhotoOutput valida a resposta da IA e ajusta cada item às
// regras do registro de alimento (nome obrigatório, peso > 0, macros >= 0).
// Itens inválidos são descartados; devolve false quando não sobra nenhum.
func normalizeFoodPhotoOutput(out foodPhotoAIOutput) (FoodPhotoResponse, bool) {
	if !out.IsFood {
		return FoodPhotoResponse{}, false
	}

	foods := make([]FoodPhotoFood, 0, len(out.Foods))
	for _, item := range out.Foods {
		if len(foods) == foodPhotoMaxItems {
			break
		}

		name := strings.TrimSpace(item.Name)
		if name == "" || item.Weight <= 0 {
			continue
		}
		if utf8.RuneCountInString(name) > foodPhotoMaxNameLength {
			name = string([]rune(name)[:foodPhotoMaxNameLength])
		}

		foods = append(foods, FoodPhotoFood{
			Name:     name,
			Weight:   item.Weight,
			Calories: max(item.Calories, 0),
			Protein:  max(item.Protein, 0),
			Carbs:    max(item.Carbs, 0),
			Fats:     max(item.Fats, 0),
		})
	}

	if len(foods) == 0 {
		return FoodPhotoResponse{}, false
	}

	return FoodPhotoResponse{Foods: foods, Explanation: strings.TrimSpace(out.Explanation)}, true
}
