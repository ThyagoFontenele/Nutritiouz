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

	ctx.BindJSON(&login)

	var user schemas.User

	if err := db.Table(tables.User).First(&user, "email = ?", login.Email).Error; err != nil {
		sendError(ctx, http.StatusNotFound, "user not found")
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(login.Password)); err != nil {
		sendError(ctx, http.StatusUnauthorized, "invalid password")
		return
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256,
		jwt.MapClaims{
			"sub":  user.ID,
			"role": "user",
			"exp":  services.GetCurrentTime().Add(time.Hour * (24 * 30)).Unix(),
		})

	tokentString, err := token.SignedString([]byte(os.Getenv("JWT_SECRET")))

	if err != nil {
		logger.Errorf("error generating token: %v", err.Error())
		sendError(ctx, http.StatusInternalServerError, "internal error")
		return
	}

	ctx.SetSameSite(http.SameSiteLaxMode)
	ctx.SetCookie("Authorization", tokentString, 3600*3600, "/", "", true, true)

	sendSuccess(ctx, user.ToResponse())
}

func LogoutHandler(ctx *gin.Context) {
	ctx.SetSameSite(http.SameSiteLaxMode)
	ctx.SetCookie("Authorization", "", -1, "/", "", true, true)

	sendSuccess(ctx, gin.H{"message": "logout successful"})
}

// func ConfirmEmailHandler(ctx *gin.Context) {
// 	token := ctx.Query("token")

// 	if token == "" {
// 		sendError(ctx, http.StatusBadRequest, "token is required")
// 		return
// 	}

// 	var confirmationToken schemas.EmailConfirmationToken

// 	if err := db.Table("EmailConfirmationToken").Where("token = ? AND used = false AND expires_at > ?",
// 		token,
// 		services.GetCurrentTime()).First(&confirmationToken).Error; err != nil {
// 		sendError(ctx, http.StatusNotFound, "invalid or expired token")
// 		return
// 	}

// 	confirmationToken.Used = true
// 	db.Table("EmailConfirmationToken").Save(&confirmationToken)
// 	db.Table(tables.User).Where("id = ?", confirmationToken.UserID).Update("email_verified", true)

// 	sendSuccess(ctx, "confirm-email", gin.H{"message": "Email confirmed successfully"})
// }
