package handler

import (
	"errors"
	"net/http"
	"strings"
	"unicode/utf8"

	tables "github.com/ThyagoFontenele/Nutritiouz/db"
	"github.com/ThyagoFontenele/Nutritiouz/schemas"
	"github.com/ThyagoFontenele/Nutritiouz/services"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// NewBatchFoodItem é um alimento que ainda não está no catálogo, com nome e
// macros completos — o caso do registro por foto, em que tudo vem da IA.
type NewBatchFoodItem struct {
	Name     string `json:"name"`
	Weight   int    `json:"weight"`
	Calories int    `json:"calories"`
	Protein  int    `json:"protein"`
	Carbs    int    `json:"carbs"`
	Fats     int    `json:"fats"`
	Quantity int    `json:"quantity"`
}

type AddNewFoodsToMealRequest struct {
	MealType schemas.MealType   `json:"mealType"`
	Day      string             `json:"day"` // formato: 2024-01-15
	Foods    []NewBatchFoodItem `json:"foods"`
}

const (
	minNewFoodNameLength = 3
	maxNewFoodNameLength = 256 // coluna UserFood.name
)

var errBatchInvalidFood = errors.New("invalid food")

// saveNewMealFoods registra vários alimentos novos numa refeição, tudo-ou-nada.
//
// Um alimento idêntico (nome, peso e macros) que o usuário já registrou é
// reaproveitado em vez de duplicado — senão fotografar o mesmo prato todo dia
// encheria o catálogo de cópias. O escopo "já registrou" é o mesmo de
// listAccessibleFoods: created_by é polimórfico e sozinho não prova posse.
//
// Se o alimento já estiver na refeição, a quantidade é somada: o usuário está
// registrando mais uma porção, não corrigindo a anterior.
func saveNewMealFoods(userID uint, request AddNewFoodsToMealRequest) (AddFoodsToMealResponse, error) {
	var empty AddFoodsToMealResponse

	if request.MealType < 1 || request.MealType > 4 {
		return empty, errBatchInvalidMealType
	}

	if len(request.Foods) == 0 {
		return empty, errBatchNoFoods
	}

	if len(request.Foods) > maxBatchFoods {
		return empty, errBatchTooManyFoods
	}

	items := make([]NewBatchFoodItem, 0, len(request.Foods))
	for _, item := range request.Foods {
		item.Name = strings.TrimSpace(item.Name)
		nameLength := utf8.RuneCountInString(item.Name)
		if nameLength < minNewFoodNameLength || nameLength > maxNewFoodNameLength ||
			item.Weight <= 0 || item.Calories < 0 || item.Protein < 0 || item.Carbs < 0 || item.Fats < 0 {
			return empty, errBatchInvalidFood
		}
		if item.Quantity <= 0 || item.Quantity > maxFoodQuantity {
			return empty, errBatchInvalidQuantity
		}
		items = append(items, item)
	}

	mealDay, err := resolveMealDay(request.Day)
	if err != nil {
		return empty, errBatchInvalidDay
	}

	// Fora da transação, pelo mesmo motivo de saveMealFoodsBatch: o refetch de
	// findOrCreateUserDayMeal depende de ler o commit de uma requisição concorrente.
	userMeal, err := findOrCreateUserDayMeal(userID, mealDay, request.MealType)
	if err != nil {
		return empty, err
	}

	var foods []schemas.FoodDTO
	err = db.Transaction(func(tx *gorm.DB) error {
		// Itens idênticos no mesmo pedido viram um só alimento com as
		// quantidades somadas; a ordem de chegada é preservada na resposta.
		order := make([]uint, 0, len(items))
		added := make(map[uint]int, len(items))
		byID := make(map[uint]schemas.UserFood, len(items))

		for _, item := range items {
			food, err := findOrCreateNewFood(tx, userID, item)
			if err != nil {
				return err
			}
			if _, seen := added[food.ID]; !seen {
				order = append(order, food.ID)
				byID[food.ID] = food
			}
			added[food.ID] += item.Quantity
		}

		foods = make([]schemas.FoodDTO, 0, len(order))
		for _, foodID := range order {
			quantity, err := addMealFoodQuantity(tx, userMeal.ID, foodID, added[foodID])
			if err != nil {
				return err
			}
			food := byID[foodID]
			foods = append(foods, food.ToResponse(quantity))
		}
		return nil
	})
	if err != nil {
		return empty, err
	}

	return AddFoodsToMealResponse{
		MealId:   userMeal.ID,
		Day:      mealDay.Format("2006-01-02"),
		MealType: request.MealType,
		Foods:    foods,
	}, nil
}

// findOrCreateNewFood reaproveita um alimento idêntico que o usuário já
// registrou numa refeição, ou cria um novo.
func findOrCreateNewFood(tx *gorm.DB, userID uint, item NewBatchFoodItem) (schemas.UserFood, error) {
	usedByUser := tx.Table(tables.MealFood+" mf").
		Select("mf.food_id").
		Joins("JOIN "+tables.UserDayMeal+" udm ON udm.id = mf.meal_id").
		Where("udm.user_id = ?", userID)

	var food schemas.UserFood
	err := tx.Table(tables.UserFood).
		Where("created_by = ? AND id IN (?)", userID, usedByUser).
		Where("LOWER(name) = LOWER(?) AND weight = ? AND calories = ? AND protein = ? AND carbs = ? AND fats = ?",
			item.Name, item.Weight, item.Calories, item.Protein, item.Carbs, item.Fats).
		Order("id").
		First(&food).Error
	if err == nil {
		return food, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return schemas.UserFood{}, err
	}

	food = schemas.UserFood{
		Name:      item.Name,
		Weight:    item.Weight,
		Calories:  item.Calories,
		Protein:   item.Protein,
		Carbs:     item.Carbs,
		Fats:      item.Fats,
		CreatedBy: userID,
		CreatedAt: services.GetCurrentTime(),
	}
	if err := tx.Table(tables.UserFood).Create(&food).Error; err != nil {
		return schemas.UserFood{}, err
	}
	return food, nil
}

// addMealFoodQuantity soma quantity ao vínculo refeição/alimento (criando-o se
// preciso) e devolve a quantidade final, limitada a maxFoodQuantity.
func addMealFoodQuantity(tx *gorm.DB, mealID, foodID uint, quantity int) (int, error) {
	var link schemas.MealFood
	err := tx.Table(tables.MealFood).
		Where("meal_id = ? AND food_id = ?", mealID, foodID).
		First(&link).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		link = schemas.MealFood{MealID: mealID, FoodID: foodID, Quantity: min(quantity, maxFoodQuantity)}
		if err := tx.Table(tables.MealFood).Create(&link).Error; err != nil {
			return 0, err
		}
		return link.Quantity, nil
	}
	if err != nil {
		return 0, err
	}

	total := min(link.Quantity+quantity, maxFoodQuantity)
	// Update explícito: MealFood não tem campo de PK, então Save() cairia no
	// ramo de upsert do GORM (ver o comentário em saveMealFoodsBatch).
	if err := tx.Table(tables.MealFood).
		Where("meal_id = ? AND food_id = ?", mealID, foodID).
		Update("quantity", total).Error; err != nil {
		return 0, err
	}
	return total, nil
}

func SaveNewMealFoodsHandler(ctx *gin.Context) {
	request := AddNewFoodsToMealRequest{}

	if err := ctx.ShouldBindJSON(&request); err != nil {
		sendError(ctx, http.StatusBadRequest, "invalid request body")
		return
	}

	authedUser := GetAuthedUser(ctx)
	if authedUser.ID == 0 {
		sendError(ctx, http.StatusUnauthorized, "unauthorized")
		return
	}

	response, err := saveNewMealFoods(authedUser.ID, request)
	if err != nil {
		switch {
		case errors.Is(err, errBatchInvalidFood):
			sendError(ctx, http.StatusBadRequest, "Cada alimento precisa de nome (3 a 256 caracteres), peso maior que 0 e macros maiores ou iguais a 0.")
		case errors.Is(err, errBatchInvalidMealType),
			errors.Is(err, errBatchNoFoods),
			errors.Is(err, errBatchTooManyFoods),
			errors.Is(err, errBatchInvalidQuantity),
			errors.Is(err, errBatchInvalidDay):
			sendError(ctx, http.StatusBadRequest, err.Error())
		default:
			logger.Errorf("error saving new meal foods: %v", err.Error())
			sendError(ctx, http.StatusInternalServerError, "error saving foods")
		}
		return
	}

	sendSuccess(ctx, response)
}
