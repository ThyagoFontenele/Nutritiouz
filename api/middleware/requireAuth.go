package middleware

import (
	"fmt"
	"net/http"
	"os"

	"github.com/ThyagoFontenele/Nutritiouz/config"
	tables "github.com/ThyagoFontenele/Nutritiouz/db"
	"github.com/ThyagoFontenele/Nutritiouz/schemas"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

func parseToken(tokenString string) (*jwt.Token, error) {
	return jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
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

// authenticate reads and validates the Authorization cookie. jwt.Parse (v5)
// rejects expired tokens automatically, so a false result means "no valid
// session" (missing cookie, bad signature, or expired token).
func authenticate(ctx *gin.Context) (jwt.MapClaims, bool) {
	tokenString, err := ctx.Cookie("Authorization")
	if err != nil {
		return nil, false
	}

	token, err := parseToken(tokenString)
	if err != nil {
		return nil, false
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok || !token.Valid {
		return nil, false
	}

	return claims, true
}

// loadPrincipal loads the user/nutritionist referenced by the claims onto the
// gin context. Returns false when the referenced account no longer exists.
func loadPrincipal(ctx *gin.Context, claims jwt.MapClaims) bool {
	db := config.GetDB()
	role := getRole(claims)
	ctx.Set("role", role)

	if role == "nutritionist" {
		var nutritionist schemas.Nutritionist
		db.Table(tables.Nutritionist).First(&nutritionist, "id = ?", claims["sub"])
		if nutritionist.ID == 0 {
			return false
		}
		ctx.Set("nutritionist", nutritionist.ToResponse())
		return true
	}

	var user schemas.User
	db.Table(tables.User).First(&user, "id = ?", claims["sub"])
	if user.ID == 0 {
		return false
	}
	ctx.Set("user", user.ToResponse())
	return true
}

// RequireAuth requires a valid session for any role.
func RequireAuth(ctx *gin.Context) {
	claims, ok := authenticate(ctx)
	if !ok || !loadPrincipal(ctx, claims) {
		ctx.AbortWithStatus(http.StatusUnauthorized)
		return
	}
	ctx.Next()
}

// RequireNutritionistAuth requires a valid session with the nutritionist role.
func RequireNutritionistAuth(ctx *gin.Context) {
	claims, ok := authenticate(ctx)
	if !ok {
		ctx.AbortWithStatus(http.StatusUnauthorized)
		return
	}
	if getRole(claims) != "nutritionist" {
		ctx.AbortWithStatus(http.StatusForbidden)
		return
	}
	if !loadPrincipal(ctx, claims) {
		ctx.AbortWithStatus(http.StatusUnauthorized)
		return
	}
	ctx.Next()
}

// Auth is optional authentication: it populates the context when a valid
// session exists and otherwise proceeds anonymously (used by /sessionInfo).
func Auth(ctx *gin.Context) {
	if claims, ok := authenticate(ctx); ok {
		loadPrincipal(ctx, claims)
	}
	ctx.Next()
}
