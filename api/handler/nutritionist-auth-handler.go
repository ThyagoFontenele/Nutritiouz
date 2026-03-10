package handler

import (
	"net/http"
	"os"
	"time"

	tables "github.com/ThyagoFontenele/Nutritiouz/db"
	"github.com/ThyagoFontenele/Nutritiouz/schemas"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

func NutritionistLoginHandler(ctx *gin.Context) {
	login := schemas.Login{}

	ctx.BindJSON(&login)

	var nutritionist schemas.Nutritionist

	if err := db.Table(tables.Nutritionist).First(&nutritionist, "email = ?", login.Email).Error; err != nil {
		sendError(ctx, http.StatusNotFound, "nutritionist not found")
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(nutritionist.Password), []byte(login.Password)); err != nil {
		sendError(ctx, http.StatusUnauthorized, "invalid password")
		return
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256,
		jwt.MapClaims{
			"sub":  nutritionist.ID,
			"role": "nutritionist",
			"exp":  time.Now().Add(time.Hour * 24).Unix(),
		})

	tokenString, err := token.SignedString([]byte(os.Getenv("JWT_SECRET")))

	if err != nil {
		logger.Errorf("error generating token: %v", err.Error())
		sendError(ctx, http.StatusInternalServerError, "internal error")
		return
	}

	domain := os.Getenv("COOKIE_DOMAIN")

	ctx.SetSameSite(http.SameSiteLaxMode)
	ctx.SetCookie("Authorization", tokenString, 3600*24, "/", domain, false, true)

	sendSuccess(ctx, nutritionist.ToResponse())
}
