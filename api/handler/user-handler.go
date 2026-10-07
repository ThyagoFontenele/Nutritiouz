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
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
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
		Weight:         roundWeight(request.Weight),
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

	// O peso do cadastro é o primeiro ponto do histórico; conta e registro
	// nascem juntos para o gráfico nunca começar vazio.
	err = db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Table(tables.User).Create(&user).Error; err != nil {
			return err
		}

		return recordWeight(tx, user.ID, user.Weight, schemas.WeightEntryInitial, user.CreatedAt)
	})

	if err != nil {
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

	persistedUser, err := applyUserUpdate(authedUser.ID, request, services.GetCurrentTime())
	if err != nil {
		switch {
		case errors.Is(err, gorm.ErrRecordNotFound):
			sendError(ctx, http.StatusNotFound, "user not found")
		case errors.Is(err, errWeightChangeLocked):
			sendError(ctx, http.StatusConflict, err.Error())
		default:
			logger.Errorf("error updating user: %v", err.Error())
			sendError(ctx, http.StatusInternalServerError, "error updating on database")
		}
		return
	}

	sendSuccess(ctx, persistedUser.ToResponse())
}

// applyUserUpdate grava o perfil e, se o peso mudou, o registro no histórico,
// na mesma transação. A linha do usuário fica travada (FOR UPDATE) até o fim:
// dois saves simultâneos não conseguem passar juntos pela checagem semanal.
// Salvar o mesmo peso não gera registro nem esbarra na trava.
func applyUserUpdate(userID uint, request validators.UpdateUserRequest, now time.Time) (schemas.User, error) {
	persistedUser := schemas.User{}

	// O hash é caro e não depende do banco, então fica fora da transação.
	passwordHash := ""
	if request.Password != "" {
		hash, err := bcrypt.GenerateFromPassword([]byte(request.Password), bcrypt.DefaultCost)
		if err != nil {
			return persistedUser, err
		}
		passwordHash = string(hash)
	}

	err := db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Table(tables.User).
			Clauses(clause.Locking{Strength: "UPDATE"}).
			First(&persistedUser, userID).Error; err != nil {
			return err
		}

		weight := roundWeight(request.Weight)
		weightChanged := weight != persistedUser.Weight

		if weightChanged {
			next, err := nextWeightChangeAt(tx, userID, now)
			if err != nil {
				return err
			}
			if next != nil {
				return errWeightChangeLocked
			}
		}

		persistedUser.Name = request.Name
		persistedUser.Email = request.Email
		persistedUser.Height = request.Height
		persistedUser.Weight = weight
		persistedUser.Allergies = request.Allergies
		persistedUser.Country = "Brasil"
		persistedUser.DietType = request.DietType
		persistedUser.Goal = request.Goal
		persistedUser.ActivityLevel = request.ActivityLevel
		persistedUser.CaloriesBurned = request.CaloriesBurned

		if passwordHash != "" {
			persistedUser.Password = passwordHash
		}

		if err := tx.Table(tables.User).Save(&persistedUser).Error; err != nil {
			return err
		}

		if weightChanged {
			return recordWeight(tx, userID, weight, schemas.WeightEntryPatientUpdate, now)
		}

		return nil
	})

	return persistedUser, err
}
