package handler

import (
	"errors"
	"fmt"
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
	// Rascunho da análise por foto ou por descrição que originou os alimentos
	// (draftId da resposta de /ai/food/photo ou /ai/food/text). Com ele, a
	// análise entra no histórico de IA junto com o registro. 0 = sem IA.
	AiDraftID uint `json:"aiDraftId"`
}

const (
	minNewFoodNameLength = 3
	maxNewFoodNameLength = 256 // coluna UserFood.name
)

var errBatchInvalidFood = errors.New("invalid food")

// saveNewMealFoods registra vários alimentos novos numa refeição, tudo-ou-nada.
//
// Um alimento com o mesmo nome e peso que o usuário já pode usar (comido ou
// prescrito) é reaproveitado em vez de duplicado, a mesma regra do registro
// manual (findAccessibleFoodByPortion). Os macros não entram na comparação: a
// IA estima valores um pouco diferentes a cada foto, e exigir macros idênticos
// encheria o catálogo de cópias da mesma porção. Ao reaproveitar, ficam os
// macros da porção existente, e a resposta traz o que foi gravado.
//
// Se o alimento já estiver na refeição, a quantidade é somada: o usuário está
// registrando mais uma porção, não corrigindo a anterior.
//
// Com AiDraftID, a análise da IA que originou o pedido vira uma interação do
// histórico na mesma transação (promoteAIDraft).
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
	var promoted bool
	err = db.Transaction(func(tx *gorm.DB) error {
		// Itens idênticos no mesmo pedido viram um só alimento com as
		// quantidades somadas; a ordem de chegada é preservada na resposta.
		order := make([]uint, 0, len(items))
		added := make(map[uint]int, len(items))
		byID := make(map[uint]schemas.UserFood, len(items))
		// Um alimento criado por este pedido só vira "usado" quando é vinculado,
		// depois do laço; sem este mapa, o segundo item igual criaria outro.
		byPortion := make(map[string]schemas.UserFood, len(items))

		for _, item := range items {
			key := fmt.Sprintf("%s|%d", normalizeFoodName(item.Name), item.Weight)
			food, seenPortion := byPortion[key]
			if !seenPortion {
				var err error
				food, err = findOrCreateNewFood(tx, userID, item)
				if err != nil {
					return err
				}
				byPortion[key] = food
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

		if request.AiDraftID != 0 {
			var err error
			promoted, err = promoteAIDraft(tx, userID, request.AiDraftID, request.MealType, mealDay.Format("2006-01-02"), items)
			if err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return empty, err
	}

	// Depois do commit: a interação nova vira badge para o nutricionista.
	if promoted {
		notifyPatientActivity(userID)
	}

	return AddFoodsToMealResponse{
		MealId:   userMeal.ID,
		Day:      mealDay.Format("2006-01-02"),
		MealType: request.MealType,
		Foods:    foods,
	}, nil
}

// findOrCreateNewFood reaproveita uma porção com o mesmo nome e peso que o
// usuário já pode usar, ou cria um alimento novo.
func findOrCreateNewFood(tx *gorm.DB, userID uint, item NewBatchFoodItem) (schemas.UserFood, error) {
	food, found, err := findAccessibleFoodByPortion(tx, userID, item.Name, item.Weight)
	if err != nil {
		return schemas.UserFood{}, err
	}
	if found {
		return food, nil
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
