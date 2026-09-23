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
	if _, ok := normalizeFoodPhotoOutput(foodPhotoAIOutput{IsFood: false, Name: "Mesa", Weight: 100}); ok {
		t.Fatal("is_food=false deveria ser rejeitado")
	}
	if _, ok := normalizeFoodPhotoOutput(foodPhotoAIOutput{IsFood: true, Name: "  ", Weight: 100}); ok {
		t.Fatal("nome vazio deveria ser rejeitado")
	}
	if _, ok := normalizeFoodPhotoOutput(foodPhotoAIOutput{IsFood: true, Name: "Arroz", Weight: 0}); ok {
		t.Fatal("peso zero deveria ser rejeitado")
	}

	got, ok := normalizeFoodPhotoOutput(foodPhotoAIOutput{
		IsFood: true, Name: " Arroz e feijão ", Weight: 250, Calories: 320, Protein: 12, Carbs: -3, Fats: 4,
	})
	if !ok {
		t.Fatal("resposta válida foi rejeitada")
	}
	if got.Name != "Arroz e feijão" || got.Carbs != 0 || got.Weight != 250 {
		t.Fatalf("normalização inesperada: %+v", got)
	}
}
