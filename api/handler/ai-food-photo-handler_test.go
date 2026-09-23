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

func newFoodPhotoRequest(t *testing.T, field string, content []byte) *http.Request {
	t.Helper()

	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	part, err := w.CreateFormFile(field, "foto.jpg")
	if err != nil {
		t.Fatalf("CreateFormFile: %v", err)
	}
	_, _ = part.Write(content)
	_ = w.Close()

	req := httptest.NewRequest(http.MethodPost, "/api/ai/food/photo", &buf)
	req.Header.Set("Content-Type", w.FormDataContentType())
	return req
}

func runFoodPhoto(req *http.Request) *httptest.ResponseRecorder {
	gin.SetMode(gin.TestMode)
	rec := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(rec)
	ctx.Request = req
	FoodPhotoHandler(ctx)
	return rec
}

func TestFoodPhotoHandlerRejectsMissingImage(t *testing.T) {
	rec := runFoodPhoto(newFoodPhotoRequest(t, "file", []byte("\xff\xd8\xff\xe0")))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, esperava 400: %s", rec.Code, rec.Body)
	}
}

func TestFoodPhotoHandlerRejectsNonImage(t *testing.T) {
	rec := runFoodPhoto(newFoodPhotoRequest(t, "image", []byte("isto não é uma imagem")))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, esperava 400: %s", rec.Code, rec.Body)
	}
}

func TestFoodPhotoHandlerRejectsOversizedBody(t *testing.T) {
	big := make([]byte, foodPhotoMaxBytes+1024)
	copy(big, "\xff\xd8\xff\xe0")
	rec := runFoodPhoto(newFoodPhotoRequest(t, "image", big))
	if rec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("status = %d, esperava 413: %s", rec.Code, rec.Body)
	}
}

func TestNormalizeFoodPhotoOutput(t *testing.T) {
	if _, ok := normalizeFoodPhotoOutput(foodPhotoAIOutput{IsFood: false, Foods: []foodPhotoAIItem{{Name: "Mesa", Weight: 100}}}); ok {
		t.Fatal("is_food=false deveria ser rejeitado")
	}
	if _, ok := normalizeFoodPhotoOutput(foodPhotoAIOutput{IsFood: true}); ok {
		t.Fatal("lista vazia deveria ser rejeitada")
	}
	if _, ok := normalizeFoodPhotoOutput(foodPhotoAIOutput{IsFood: true, Foods: []foodPhotoAIItem{{Name: "  ", Weight: 100}, {Name: "Arroz", Weight: 0}}}); ok {
		t.Fatal("só itens inválidos deveria ser rejeitado")
	}

	got, ok := normalizeFoodPhotoOutput(foodPhotoAIOutput{
		IsFood: true,
		Foods: []foodPhotoAIItem{
			{Name: " Arroz branco ", Weight: 150, Calories: 190, Protein: 4, Carbs: -3, Fats: 0},
			{Name: "", Weight: 50},
			{Name: "Feijão carioca", Weight: 100, Calories: 76, Protein: 5, Carbs: 14, Fats: 1},
		},
		Explanation: " Arroz e feijão. ",
	})
	if !ok {
		t.Fatal("resposta válida foi rejeitada")
	}
	if len(got.Foods) != 2 || got.Foods[0].Name != "Arroz branco" || got.Foods[0].Carbs != 0 || got.Foods[1].Name != "Feijão carioca" {
		t.Fatalf("normalização inesperada: %+v", got)
	}
	if got.Explanation != "Arroz e feijão." {
		t.Fatalf("explanation = %q", got.Explanation)
	}
}

func TestNormalizeFoodPhotoOutputCapsItems(t *testing.T) {
	items := make([]foodPhotoAIItem, foodPhotoMaxItems+5)
	for i := range items {
		items[i] = foodPhotoAIItem{Name: "Item", Weight: 10}
	}
	got, ok := normalizeFoodPhotoOutput(foodPhotoAIOutput{IsFood: true, Foods: items})
	if !ok || len(got.Foods) != foodPhotoMaxItems {
		t.Fatalf("esperava %d itens, veio %d", foodPhotoMaxItems, len(got.Foods))
	}
}
