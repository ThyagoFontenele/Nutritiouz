package handler

import (
	"net/http"
	"os"
	"time"

	tables "github.com/ThyagoFontenele/Nutritiouz/db"
	"github.com/ThyagoFontenele/Nutritiouz/schemas"
	"github.com/ThyagoFontenele/Nutritiouz/services"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

func LoginHandler(ctx *gin.Context) {
	login := schemas.Login{}

	if err := ctx.ShouldBindJSON(&login); err != nil {
		sendError(ctx, http.StatusBadRequest, "invalid payload")
		return
	}

	var user schemas.User

	if err := db.Table(tables.User).First(&user, "email = ?", login.Email).Error; err != nil {
		sendError(ctx, http.StatusUnauthorized, "invalid credentials")
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(login.Password)); err != nil {
		sendError(ctx, http.StatusUnauthorized, "invalid credentials")
		return
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256,
		jwt.MapClaims{
			"sub":  user.ID,
			"role": "user",
			"exp":  services.GetCurrentTime().Add(time.Hour * (24 * 30)).Unix(),
		})

	tokenString, err := token.SignedString([]byte(os.Getenv("JWT_SECRET")))

	if err != nil {
		logger.Errorf("error generating token: %v", err.Error())
		sendError(ctx, http.StatusInternalServerError, "internal error")
		return
	}

	// maxAge alinhado ao exp do token (30 dias)
	ctx.SetSameSite(http.SameSiteLaxMode)
	ctx.SetCookie("Authorization", tokenString, 3600*24*30, "/", "", true, true)

	sendSuccess(ctx, user.ToResponse())
}

func LogoutHandler(ctx *gin.Context) {
	ctx.SetSameSite(http.SameSiteLaxMode)
	ctx.SetCookie("Authorization", "", -1, "/", "", true, true)

	sendSuccess(ctx, gin.H{"message": "logout successful"})
}
