package handler

import (
	"errors"
	"net/http"
	"time"

	tables "github.com/ThyagoFontenele/Nutritiouz/db"
	"github.com/ThyagoFontenele/Nutritiouz/schemas"
	"github.com/ThyagoFontenele/Nutritiouz/services"
	"github.com/ThyagoFontenele/Nutritiouz/validators"
	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

// errInvalidBirthDate separa a data mal formatada (culpa do payload, 400) do
// erro de hash (culpa nossa, 500) na volta de newUserFromRequest.
var errInvalidBirthDate = errors.New("error parsing birthDate")

// newUserFromRequest monta o usuário já com a senha hasheada. Vive fora do
// handler porque o cadastro feito pelo nutricionista usa o mesmo payload e
// precisa gerar exatamente a mesma conta que o auto-cadastro geraria.
func newUserFromRequest(request validators.SaveUserRequest) (schemas.User, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(request.Password), bcrypt.DefaultCost)
	if err != nil {
		return schemas.User{}, err
	}

	birthDate, err := time.Parse(time.RFC3339, request.BirthDate)
	if err != nil {
		return schemas.User{}, errInvalidBirthDate
	}

	return schemas.User{
		Name:           request.Name,
		Email:          request.Email,
		Password:       string(hash),
		Height:         request.Height,
		Weight:         request.Weight,
		Gender:         request.Gender,
		Goal:           request.Goal,
		DietType:       request.DietType,
		ActivityLevel:  request.ActivityLevel,
		Allergies:      request.Allergies,
		CaloriesBurned: request.CaloriesBurned,
		BirthDate:      birthDate,
		Country:        "Brasil",
		CreatedAt:      services.GetCurrentTime(),
	}, nil
}

func userEmailTaken(email string) bool {
	var existingUser schemas.User
	return db.Table(tables.User).Where("email = ?", email).First(&existingUser).Error == nil
}

func CreateUserHandler(ctx *gin.Context) {
	request := validators.SaveUserRequest{}

	if err := ctx.ShouldBindJSON(&request); err != nil {
		sendError(ctx, http.StatusBadRequest, "invalid payload")
		return
	}

	if err := request.Validate(); err != nil {
		logger.Errorf("validation error: %v", err.Error())
		sendError(ctx, http.StatusBadRequest, err.Error())
		return
	}

	if userEmailTaken(request.Email) {
		sendError(ctx, http.StatusBadRequest, "this email already registered")
		return
	}

	user, err := newUserFromRequest(request)
	if err != nil {
		if errors.Is(err, errInvalidBirthDate) {
			sendError(ctx, http.StatusBadRequest, "error parsing birthDate")
			return
		}

		logger.Errorf("error building user: %v", err.Error())
		sendError(ctx, http.StatusInternalServerError, "internal error")
		return
	}

	if err := db.Table(tables.User).Create(&user).Error; err != nil {
		logger.Errorf("error creating: %v", err.Error())
		sendError(ctx, http.StatusInternalServerError, "error creating on database")
		return
	}

	sendSuccess(ctx, user.ToResponse())
}

func DeleteUserHandler(ctx *gin.Context) {
	authedUser := GetAuthedUser(ctx)

	user := schemas.User{}

	if err := db.Table(tables.User).First(&user, authedUser.ID).Error; err != nil {
		sendError(ctx, http.StatusNotFound, "user not found")
		return
	}

	if err := db.Table(tables.User).Delete(&user).Error; err != nil {
		sendError(ctx, http.StatusInternalServerError, "error deleting")
		return
	}

	sendSuccess(ctx, user.ToResponse())
}

func UpdateUserHandler(ctx *gin.Context) {
	request := validators.UpdateUserRequest{}

	if err := ctx.ShouldBindJSON(&request); err != nil {
		sendError(ctx, http.StatusBadRequest, "invalid payload")
		return
	}

	if err := request.Validate(); err != nil {
		logger.Errorf("validation error: %v", err.Error())
		sendError(ctx, http.StatusBadRequest, err.Error())
		return
	}

	authedUser := GetAuthedUser(ctx)

	persistedUser := schemas.User{}

	if err := db.Table(tables.User).First(&persistedUser, authedUser.ID).Error; err != nil {
		sendError(ctx, http.StatusNotFound, "user not found")
		return
	}

	persistedUser.Name = request.Name
	persistedUser.Email = request.Email
	persistedUser.Height = request.Height
	persistedUser.Weight = request.Weight
	persistedUser.Allergies = request.Allergies
	persistedUser.Country = "Brasil"
	persistedUser.DietType = request.DietType
	persistedUser.Goal = request.Goal
	persistedUser.ActivityLevel = request.ActivityLevel
	persistedUser.CaloriesBurned = request.CaloriesBurned

	// Only update password if provided and not empty
	if request.Password != "" {
		hash, cryptErr := bcrypt.GenerateFromPassword([]byte(request.Password), bcrypt.DefaultCost)

		if cryptErr != nil {
			logger.Errorf("error hashing password: %v", cryptErr.Error())
			sendError(ctx, http.StatusInternalServerError, "internal error")
			return
		}

		persistedUser.Password = string(hash)
	}

	if err := db.Table(tables.User).Save(&persistedUser).Error; err != nil {
		logger.Errorf("error creating: %v", err.Error())
		sendError(ctx, http.StatusInternalServerError, "error creating on database")
		return
	}

	sendSuccess(ctx, persistedUser.ToResponse())
}
