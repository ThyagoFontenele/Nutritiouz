package middleware

import (
	"fmt"
	"net/http"
	"os"

	"github.com/ThyagoFontenele/Nutritiouz/config"
	tables "github.com/ThyagoFontenele/Nutritiouz/db"
	"github.com/ThyagoFontenele/Nutritiouz/schemas"
	"github.com/ThyagoFontenele/Nutritiouz/services"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt"
)

func parseToken(tokenString string) (*jwt.Token, error) {
	return jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("Unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(os.Getenv("JWT_SECRET")), nil
	})
}

func getRole(claims jwt.MapClaims) string {
	if role, ok := claims["role"].(string); ok {
		return role
	}
	return "user"
}

func RequireAuth(ctx *gin.Context) {
	tokenString, err := ctx.Cookie("Authorization")

	if err != nil {
		ctx.AbortWithStatus(http.StatusUnauthorized)
		return
	}

	token, err := parseToken(tokenString)
	if err != nil {
		ctx.AbortWithStatus(http.StatusUnauthorized)
		return
	}

	if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
		if float64(services.GetCurrentTime().Unix()) > claims["exp"].(float64) {
			ctx.AbortWithStatus(http.StatusUnauthorized)
			return
		}

		db := config.GetDB()
		role := getRole(claims)
		ctx.Set("role", role)

		if role == "nutritionist" {
			var nutritionist schemas.Nutritionist
			db.Table(tables.Nutritionist).First(&nutritionist, "id = ?", claims["sub"])
			if nutritionist.ID == 0 {
				ctx.AbortWithStatus(http.StatusUnauthorized)
				return
			}
			ctx.Set("nutritionist", nutritionist.ToResponse())
		} else {
			var user schemas.User
			db.Table(tables.User).First(&user, "id = ?", claims["sub"])
			if user.ID == 0 {
				ctx.AbortWithStatus(http.StatusUnauthorized)
				return
			}
			ctx.Set("user", user.ToResponse())
		}

		ctx.Next()
	} else {
		ctx.AbortWithStatus(http.StatusUnauthorized)
	}
}

func RequireNutritionistAuth(ctx *gin.Context) {
	tokenString, err := ctx.Cookie("Authorization")

	if err != nil {
		ctx.AbortWithStatus(http.StatusUnauthorized)
		return
	}

	token, err := parseToken(tokenString)
	if err != nil {
		ctx.AbortWithStatus(http.StatusUnauthorized)
		return
	}

	if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
		if float64(services.GetCurrentTime().Unix()) > claims["exp"].(float64) {
			ctx.AbortWithStatus(http.StatusUnauthorized)
			return
		}

		role := getRole(claims)
		if role != "nutritionist" {
			ctx.AbortWithStatus(http.StatusForbidden)
			return
		}

		var nutritionist schemas.Nutritionist
		db := config.GetDB()
		db.Table(tables.Nutritionist).First(&nutritionist, "id = ?", claims["sub"])

		if nutritionist.ID == 0 {
			ctx.AbortWithStatus(http.StatusUnauthorized)
			return
		}

		ctx.Set("role", role)
		ctx.Set("nutritionist", nutritionist.ToResponse())

		ctx.Next()
	} else {
		ctx.AbortWithStatus(http.StatusUnauthorized)
	}
}

func Auth(ctx *gin.Context) {
	tokenString, err := ctx.Cookie("Authorization")

	if err != nil {
		return
	}

	token, err := parseToken(tokenString)
	if err != nil {
		return
	}

	if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
		if float64(services.GetCurrentTime().Unix()) > claims["exp"].(float64) {
			ctx.AbortWithStatus(http.StatusUnauthorized)
			return
		}

		db := config.GetDB()
		role := getRole(claims)
		ctx.Set("role", role)

		if role == "nutritionist" {
			var nutritionist schemas.Nutritionist
			db.Table(tables.Nutritionist).First(&nutritionist, "id = ?", claims["sub"])
			if nutritionist.ID == 0 {
				return
			}
			ctx.Set("nutritionist", nutritionist.ToResponse())
		} else {
			var user schemas.User
			db.Table(tables.User).First(&user, "id = ?", claims["sub"])
			if user.ID == 0 {
				return
			}
			ctx.Set("user", user.ToResponse())
		}

		ctx.Next()
	}
}
