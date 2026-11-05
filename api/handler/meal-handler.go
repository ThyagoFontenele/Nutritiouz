package handler

import (
	"errors"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	tables "github.com/ThyagoFontenele/Nutritiouz/db"
	"github.com/ThyagoFontenele/Nutritiouz/schemas"
	"github.com/ThyagoFontenele/Nutritiouz/services"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type AddFoodToMealRequest struct {
	MealType schemas.MealType `json:"mealType"`
	MealId   uint             `json:"mealId"` // opcional, usado para atualizar uma meal existente
	Day      string           `json:"day"`    // formato: 2024-01-15
	Food     schemas.FoodDTO  `json:"food"`
	// Só na resposta: o alimento que saiu da refeição porque a edição virou uma
	// nova porção (ver saveMealFood). O front o remove da tela.
	ReplacedFoodID uint `json:"replacedFoodId,omitempty"`
}

type ListMealsRequest struct {
	Day string `form:"day"` // format: 2024-01-15
}

type ListMealRangeRequest struct {
	From string `form:"from"` // format: 2024-01-15
	To   string `form:"to"`   // format: 2024-01-15
}

type DayTotalsResponse struct {
	Day      string `json:"day"`
	Calories int    `json:"calories"`
	Protein  int    `json:"protein"`
	Carbs    int    `json:"carbs"`
	Fats     int    `json:"fats"`
}

// BatchFoodItem é um item do registro em lote: só id do catálogo e quantidade.
// O lote nunca cria UserFood, por isso não carrega nome nem macros.
type BatchFoodItem struct {
	ID       uint `json:"id"`
	Quantity int  `json:"quantity"`
}

type AddFoodsToMealRequest struct {
	MealType schemas.MealType `json:"mealType"`
	Day      string           `json:"day"` // formato: 2024-01-15
	Foods    []BatchFoodItem  `json:"foods"`
}

type AddFoodsToMealResponse struct {
	MealId uint `json:"mealId"`
	// Day é string formatada, e não time.Time, para casar com o campo `day` que
	// o frontend envia e guarda (YYYY-MM-DD).
	Day      string            `json:"day"`
	MealType schemas.MealType  `json:"mealType"`
	Foods    []schemas.FoodDTO `json:"foods"`
}

const mealRangeMaxDays = 366

const (
	maxAccessibleFoods = 500
	maxBatchFoods      = 50
	maxFoodQuantity    = 999
)

// Sentinelas do registro em lote. A função de domínio as devolve e o handler
// HTTP as traduz em código de status.
var (
	errBatchInvalidMealType = errors.New("invalid meal type")
	errBatchNoFoods         = errors.New("foods is required")
	errBatchTooManyFoods    = errors.New("too many foods")
	errBatchInvalidQuantity = errors.New("invalid quantity")
	errBatchInvalidFoodID   = errors.New("invalid food id")
	errBatchInvalidDay      = errors.New("invalid day format, use YYYY-MM-DD")
	errBatchFoodNotFound    = errors.New("food not found")
)

func RemoveFoodFromMealHandler(ctx *gin.Context) {
	mealID := ctx.Query("mealId")
	foodID := ctx.Query("foodId")

	if mealID == "" {
		sendError(ctx, http.StatusBadRequest, "mealId is required")
		return
	}

	if foodID == "" {
		sendError(ctx, http.StatusBadRequest, "foodId is required")
		return
	}

	mealIDUint, err := strconv.ParseUint(mealID, 10, 32)
	if err != nil {
		sendError(ctx, http.StatusBadRequest, "invalid mealId")
		return
	}

	authedUser := GetAuthedUser(ctx)

	// Verificar se a meal pertence ao usuário
	var userMeal schemas.UserDayMeal
	if err := db.Table(tables.UserDayMeal).Where("id = ? AND user_id = ?", mealIDUint, authedUser.ID).First(&userMeal).Error; err != nil {
		sendError(ctx, http.StatusNotFound, "meal not found")
		return
	}

	var userMealFood schemas.MealFood
	if err := db.Table(tables.MealFood).Where("meal_id = ? AND food_id = ?", mealID, foodID).First(&userMealFood).Error; err != nil {
		sendError(ctx, http.StatusNotFound, "food not found in meal")
		return
	}

	if err := db.Table(tables.MealFood).Where("meal_id = ? AND food_id = ?", mealID, foodID).Delete(&userMealFood).Error; err != nil {
		logger.Errorf("error removing food from meal: %v", err.Error())
		sendError(ctx, http.StatusInternalServerError, "error removing food")
		return
	}

	// Só apagar o UserFood se ele não estiver em nenhuma outra refeição nem
	// vinculado a um paciente por um nutricionista (evita deletar alimento
	// prescrito e deixar a bridge NutritionistPatientFood órfã).
	var mealFoodCount int64
	if err := db.Table(tables.MealFood).Where("food_id = ?", foodID).Count(&mealFoodCount).Error; err != nil {
		logger.Errorf("error counting food usage: %v", err.Error())
	} else if mealFoodCount == 0 {
		var patientFoodCount int64
		db.Table(tables.NutritionistPatientFood).Where("food_id = ?", foodID).Count(&patientFoodCount)
		if patientFoodCount == 0 {
			if err := db.Table(tables.UserFood).Where("id = ?", foodID).Delete(&schemas.UserFood{}).Error; err != nil {
				logger.Errorf("error deleting unused food: %v", err.Error())
			}
		}
	}

	sendSuccess(ctx, userMealFood)
}

func ListMealsHandler(ctx *gin.Context) {
	var request ListMealsRequest
	if err := ctx.ShouldBindQuery(&request); err != nil {
		sendError(ctx, http.StatusBadRequest, "invalid query parameters")
		return
	}

	authedUser := GetAuthedUser(ctx)
	now := services.GetCurrentTime().Add(-3 * time.Hour)

	var mealDay time.Time
	var err error
	if request.Day == "" {
		// Se não fornecido, usar data atual (UTC-3)
		mealDay = now
	} else {
		mealDay, err = time.Parse("2006-01-02", request.Day)
		if err != nil {
			sendError(ctx, http.StatusBadRequest, "invalid day format, use YYYY-MM-DD")
			return
		}
	}

	responses, err := fetchDayMeals(authedUser.ID, mealDay.Format("2006-01-02"))
	if err != nil {
		logger.Errorf("error retrieving user meals: %v", err.Error())
		sendError(ctx, http.StatusInternalServerError, "error retrieving meals")
		return
	}

	sendSuccess(ctx, responses)
}

// fetchDayMeals carrega as refeições de (usuário, dia) com seus alimentos, na
// mesma forma que a resposta de GET /meal. `day` deve vir formatado como
// YYYY-MM-DD. Reutilizada tanto pelo diário do próprio usuário quanto pela
// visão de histórico do nutricionista.
func fetchDayMeals(userID uint, day string) ([]schemas.UserDayMealResponse, error) {
	// Buscar todas as meals do usuário para o dia especificado, ordenadas por tipo
	var userMeals []schemas.UserDayMeal
	if err := db.Table(tables.UserDayMeal).
		Where("user_id = ? AND day = ?", userID, day).
		Order("type ASC").
		Find(&userMeals).Error; err != nil {
		return nil, err
	}

	// Para cada meal, buscar seus alimentos
	responses := make([]schemas.UserDayMealResponse, len(userMeals))
	for i, meal := range userMeals {
		responses[i] = schemas.UserDayMealResponse{
			ID:   meal.ID,
			Type: meal.Type,
			Day:  meal.Day,
		}

		var mealFoods []struct {
			MealID int
			schemas.FoodDTO
		}

		if err := db.Table(tables.MealFood+" meal_food").
			Select("meal_food.*, user_food.*").
			Joins("JOIN "+tables.UserFood+" user_food ON meal_food.food_id = user_food.id").
			Where("meal_food.meal_id = ?", meal.ID).
			Scan(&mealFoods).Error; err != nil {
			logger.Errorf("error retrieving meal foods: %v", err.Error())
			continue
		}

		foods := make([]schemas.FoodDTO, len(mealFoods))
		for j, mf := range mealFoods {
			foods[j] = schemas.FoodDTO{
				ID:       mf.ID,
				Name:     mf.Name,
				Weight:   mf.Weight,
				Calories: mf.Calories,
				Protein:  mf.Protein,
				Carbs:    mf.Carbs,
				Fats:     mf.Fats,
				Quantity: mf.Quantity,
			}
		}

		responses[i].Foods = foods
	}

	return responses, nil
}

// parseMealRange valida o período (`from`/`to`, YYYY-MM-DD, até
// mealRangeMaxDays) e responde o 400 adequado quando ele é inválido.
func parseMealRange(ctx *gin.Context) (from, to time.Time, ok bool) {
	var request ListMealRangeRequest
	if err := ctx.ShouldBindQuery(&request); err != nil {
		sendError(ctx, http.StatusBadRequest, "invalid query parameters")
		return from, to, false
	}

	if request.From == "" || request.To == "" {
		sendError(ctx, http.StatusBadRequest, "from and to are required")
		return from, to, false
	}

	from, err := time.Parse("2006-01-02", request.From)
	if err != nil {
		sendError(ctx, http.StatusBadRequest, "invalid from format, use YYYY-MM-DD")
		return from, to, false
	}

	to, err = time.Parse("2006-01-02", request.To)
	if err != nil {
		sendError(ctx, http.StatusBadRequest, "invalid to format, use YYYY-MM-DD")
		return from, to, false
	}

	if to.Before(from) {
		sendError(ctx, http.StatusBadRequest, "to must be on or after from")
		return from, to, false
	}

	if int(to.Sub(from).Hours()/24) >= mealRangeMaxDays {
		sendError(ctx, http.StatusBadRequest, "range too large")
		return from, to, false
	}

	return from, to, true
}

// fetchMealRangeTotals soma calorias e macros por dia do período, só dos dias
// com alguma refeição registrada. Compartilhado pelo próprio usuário
// (GET /meal/range) e pelo nutricionista (GET /nutritionist/patients/:id/meals/range).
func fetchMealRangeTotals(userID uint, from, to time.Time) ([]DayTotalsResponse, error) {
	type rangeRow struct {
		Day      time.Time
		Calories int
		Protein  int
		Carbs    int
		Fats     int
	}

	var rows []rangeRow
	query := `
		SELECT
			udm.day                            AS day,
			COALESCE(SUM(uf.calories * mf.quantity), 0) AS calories,
			COALESCE(SUM(uf.protein  * mf.quantity), 0) AS protein,
			COALESCE(SUM(uf.carbs    * mf.quantity), 0) AS carbs,
			COALESCE(SUM(uf.fats     * mf.quantity), 0) AS fats
		FROM ` + tables.UserDayMeal + ` udm
		LEFT JOIN ` + tables.MealFood + ` mf ON mf.meal_id = udm.id
		LEFT JOIN ` + tables.UserFood + ` uf ON uf.id      = mf.food_id
		WHERE udm.user_id = ? AND udm.day BETWEEN ? AND ?
		GROUP BY udm.day
		ORDER BY udm.day ASC`

	if err := db.Raw(query, userID, from.Format("2006-01-02"), to.Format("2006-01-02")).Scan(&rows).Error; err != nil {
		return nil, err
	}

	responses := make([]DayTotalsResponse, len(rows))
	for i, row := range rows {
		responses[i] = DayTotalsResponse{
			Day:      row.Day.Format("2006-01-02"),
			Calories: row.Calories,
			Protein:  row.Protein,
			Carbs:    row.Carbs,
			Fats:     row.Fats,
		}
	}

	return responses, nil
}

func ListMealRangeHandler(ctx *gin.Context) {
	from, to, ok := parseMealRange(ctx)
	if !ok {
		return
	}

	authedUser := GetAuthedUser(ctx)

	responses, err := fetchMealRangeTotals(authedUser.ID, from, to)
	if err != nil {
		logger.Errorf("error retrieving meal range: %v", err.Error())
		sendError(ctx, http.StatusInternalServerError, "error retrieving meal range")
		return
	}

	sendSuccess(ctx, responses)
}

// resolveMealDay normaliza a data de uma refeição: sem valor, usa a data atual
// em UTC-3; com valor, exige o formato YYYY-MM-DD. O retorno é sempre
// meia-noite UTC, para casar com a coluna DATE de UserDayMeal.
func resolveMealDay(day string) (time.Time, error) {
	mealDay := services.GetCurrentTime().Add(-3 * time.Hour)

	if day != "" {
		parsed, err := time.Parse("2006-01-02", day)
		if err != nil {
			return time.Time{}, err
		}
		mealDay = parsed
	}

	return time.Date(mealDay.Year(), mealDay.Month(), mealDay.Day(), 0, 0, 0, 0, time.UTC), nil
}

// findOrCreateUserDayMeal busca a refeição de (usuário, dia, tipo) ou a cria.
// Deve ser chamada FORA de uma transação: o refetch depois da violação da
// UNIQUE depende de ler o que uma requisição concorrente acabou de commitar.
func findOrCreateUserDayMeal(userID uint, day time.Time, mealType schemas.MealType) (schemas.UserDayMeal, error) {
	dayStr := day.Format("2006-01-02")

	var userMeal schemas.UserDayMeal
	if err := db.Table(tables.UserDayMeal).
		Where("user_id = ? AND day = ? AND type = ?", userID, dayStr, mealType).
		First(&userMeal).Error; err == nil {
		return userMeal, nil
	}

	userMeal = schemas.UserDayMeal{Type: mealType, UserID: userID, Day: day}
	if err := db.Table(tables.UserDayMeal).Create(&userMeal).Error; err != nil {
		// Uma requisição concorrente pode ter criado a mesma refeição
		// (constraint UNIQUE user_id+day+type). Nesse caso, rebusca.
		if fetchErr := db.Table(tables.UserDayMeal).
			Where("user_id = ? AND day = ? AND type = ?", userID, dayStr, mealType).
			First(&userMeal).Error; fetchErr != nil {
			return schemas.UserDayMeal{}, err
		}
	}

	return userMeal, nil
}

var errMealFoodNotFound = errors.New("food not found")

func SaveMealFoodHandler(ctx *gin.Context) {
	request := AddFoodToMealRequest{}

	if err := ctx.ShouldBindJSON(&request); err != nil {
		sendError(ctx, http.StatusBadRequest, "invalid request body")
		return
	}

	if request.MealType < 1 || request.MealType > 4 {
		sendError(ctx, http.StatusBadRequest, "invalid meal type")
		return
	}

	if request.Food.Quantity <= 0 {
		sendError(ctx, http.StatusBadRequest, "quantity must be greater than 0")
		return
	}

	authedUser := GetAuthedUser(ctx)

	mealDay, err := resolveMealDay(request.Day)
	if err != nil {
		sendError(ctx, http.StatusBadRequest, "invalid day format, use YYYY-MM-DD")
		return
	}

	response, err := saveMealFood(authedUser.ID, mealDay, request)
	if err != nil {
		if errors.Is(err, errMealFoodNotFound) {
			sendError(ctx, http.StatusNotFound, "food not found")
			return
		}
		logger.Errorf("error saving meal food: %v", err.Error())
		sendError(ctx, http.StatusInternalServerError, "error saving food")
		return
	}

	sendSuccess(ctx, response)
}

// saveMealFood registra um alimento numa refeição, pelo formulário "Registrar".
//
// Com id, o alimento vem do autocomplete ou da edição de um item da refeição.
// Se o usuário mudou nome, peso ou macros, a linha existente só é alterada no
// lugar quando o único uso dela é nesta mesma refeição (a edição de um item).
// Em qualquer outro caso, alterá-la reescreveria refeições de outros dias ou a
// prescrição do nutricionista: o que o usuário salvou vira uma nova porção.
// Esse é o caminho de escolher "Arroz branco 150g" no autocomplete e mudar o
// peso para 100g.
//
// Se o alimento original estava nesta refeição, a nova porção toma o lugar
// dele, e a resposta diz qual saiu em ReplacedFoodID.
func saveMealFood(userID uint, mealDay time.Time, request AddFoodToMealRequest) (AddFoodToMealRequest, error) {
	request.ReplacedFoodID = 0

	userMeal, err := findOrCreateUserDayMeal(userID, mealDay, request.MealType)
	if err != nil {
		return request, err
	}

	if request.Food.ID == 0 {
		return addPortionToMeal(userID, userMeal, request)
	}

	accessible, err := isAccessibleFood(userID, request.Food.ID)
	if err != nil {
		return request, err
	}
	if !accessible {
		return request, errMealFoodNotFound
	}

	var food schemas.UserFood
	if err := db.Table(tables.UserFood).First(&food, request.Food.ID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return request, errMealFoodNotFound
		}
		return request, err
	}

	if !foodChanged(food, request.Food) {
		return linkFoodToMeal(userMeal, food, request)
	}

	var usageCount int64
	if err := db.Table(tables.MealFood).Where("food_id = ?", food.ID).Count(&usageCount).Error; err != nil {
		return request, err
	}
	inThisMeal, err := isFoodInMeal(userMeal.ID, food.ID)
	if err != nil {
		return request, err
	}

	if usageCount == 1 && inThisMeal {
		food.Name = strings.TrimSpace(request.Food.Name)
		food.Weight = request.Food.Weight
		food.Calories = request.Food.Calories
		food.Protein = request.Food.Protein
		food.Carbs = request.Food.Carbs
		food.Fats = request.Food.Fats

		if err := db.Table(tables.UserFood).Save(&food).Error; err != nil {
			return request, err
		}
		return linkFoodToMeal(userMeal, food, request)
	}

	originalID := food.ID
	request.Food.ID = 0
	response, err := addPortionToMeal(userID, userMeal, request)
	if err != nil {
		return response, err
	}

	if inThisMeal && response.Food.ID != originalID {
		if err := db.Table(tables.MealFood).
			Where("meal_id = ? AND food_id = ?", userMeal.ID, originalID).
			Delete(&schemas.MealFood{}).Error; err != nil {
			return response, err
		}
		response.ReplacedFoodID = originalID
	}
	return response, nil
}

func foodChanged(food schemas.UserFood, dto schemas.FoodDTO) bool {
	return food.Name != dto.Name ||
		food.Weight != dto.Weight ||
		food.Calories != dto.Calories ||
		food.Protein != dto.Protein ||
		food.Carbs != dto.Carbs ||
		food.Fats != dto.Fats
}

// addPortionToMeal registra uma porção sem id. Um alimento acessível com o
// mesmo nome e peso é reaproveitado em vez de duplicado: a busca mostra uma
// porção por nome, então o usuário pode digitar o peso de uma porção que já
// tem sem enxergá-la. Os macros salvos são os dessa porção, e a resposta os
// traz para a tela mostrar o que ficou gravado.
func addPortionToMeal(userID uint, userMeal schemas.UserDayMeal, request AddFoodToMealRequest) (AddFoodToMealRequest, error) {
	food, found, err := findAccessibleFoodByPortion(db, userID, request.Food.Name, request.Food.Weight)
	if err != nil {
		return request, err
	}

	if !found {
		food = schemas.UserFood{
			Name:      strings.TrimSpace(request.Food.Name),
			Weight:    request.Food.Weight,
			Calories:  request.Food.Calories,
			Protein:   request.Food.Protein,
			Carbs:     request.Food.Carbs,
			Fats:      request.Food.Fats,
			CreatedBy: userID,
			CreatedAt: services.GetCurrentTime(),
		}
		if err := db.Table(tables.UserFood).Create(&food).Error; err != nil {
			return request, err
		}
	}

	return linkFoodToMeal(userMeal, food, request)
}

// linkFoodToMeal põe o alimento na refeição com a quantidade pedida; se ele já
// estiver lá, a quantidade é substituída.
func linkFoodToMeal(userMeal schemas.UserDayMeal, food schemas.UserFood, request AddFoodToMealRequest) (AddFoodToMealRequest, error) {
	link := schemas.MealFood{MealID: userMeal.ID, FoodID: food.ID, Quantity: request.Food.Quantity}

	inMeal, err := isFoodInMeal(userMeal.ID, food.ID)
	if err != nil {
		return request, err
	}

	if inMeal {
		// Update explícito: MealFood não tem campo de PK, então Save() cairia no
		// ramo de upsert do GORM (ver o comentário em saveMealFoodsBatch).
		err = db.Table(tables.MealFood).
			Where("meal_id = ? AND food_id = ?", userMeal.ID, food.ID).
			Update("quantity", link.Quantity).Error
	} else {
		err = db.Table(tables.MealFood).Create(&link).Error
	}
	if err != nil {
		return request, err
	}

	request.MealId = userMeal.ID
	request.Food = food.ToResponse(link.Quantity)
	return request, nil
}

func isFoodInMeal(mealID, foodID uint) (bool, error) {
	var n int64
	err := db.Table(tables.MealFood).Where("meal_id = ? AND food_id = ?", mealID, foodID).Count(&n).Error
	return n > 0, err
}

// accessibleFoodIDs são os alimentos que o usuário pode usar: os que ele já
// comeu e os que o nutricionista prescreveu. Mesmo escopo de
// listAccessibleFoods, sem depender do created_by polimórfico.
func accessibleFoodIDs(conn *gorm.DB, userID uint) *gorm.DB {
	used := conn.Table(tables.MealFood+" mf").
		Select("mf.food_id").
		Joins("JOIN "+tables.UserDayMeal+" udm ON udm.id = mf.meal_id").
		Where("udm.user_id = ?", userID)
	prescribed := conn.Table(tables.NutritionistPatientFood).
		Select("food_id").
		Where("patient_id = ?", userID)
	return conn.Table(tables.UserFood).
		Select("id").
		Where("id IN (?) OR id IN (?)", used, prescribed)
}

func isAccessibleFood(userID, foodID uint) (bool, error) {
	var n int64
	err := db.Table(tables.UserFood).
		Where("id = ? AND id IN (?)", foodID, accessibleFoodIDs(db, userID)).
		Count(&n).Error
	return n > 0, err
}

// findAccessibleFoodByPortion acha, entre os alimentos que o usuário pode usar,
// um com o mesmo nome (sem diferenciar maiúsculas e espaços nas pontas) e o
// mesmo peso. É a regra de reaproveitamento do registro manual e do em lote.
// conn permite rodar dentro de uma transação.
func findAccessibleFoodByPortion(conn *gorm.DB, userID uint, name string, weight int) (schemas.UserFood, bool, error) {
	var food schemas.UserFood
	err := conn.Table(tables.UserFood).
		Where("id IN (?)", accessibleFoodIDs(conn, userID)).
		Where("LOWER(TRIM(name)) = LOWER(TRIM(?)) AND weight = ?", name, weight).
		Order("id").
		First(&food).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return schemas.UserFood{}, false, nil
	}
	if err != nil {
		return schemas.UserFood{}, false, err
	}
	return food, true, nil
}

// listAccessibleFoods devolve o catálogo de alimentos que o usuário pode usar
// numa refeição: os que ele já registrou (pelo histórico de refeições) e os que
// seu nutricionista prescreveu, estes sinalizados em ByNutritionist.
//
// O escopo deliberadamente NÃO usa UserFood.created_by. Aquele id é polimórfico
// (User.id ou Nutritionist.id, sem FK), então filtrar por ele (a) vazaria os
// alimentos do nutricionista cujo id coincide com o do usuário e (b) esconderia
// alimentos que o usuário come mas foram criados pelo nutricionista e depois
// desprescritos — DeletePatientFoodHandler apaga a ponte e preserva o UserFood.
func listAccessibleFoods(userID uint) ([]schemas.FoodDTO, error) {
	usedFoodIDs := db.Table(tables.MealFood+" mf").
		Select("mf.food_id").
		Joins("JOIN "+tables.UserDayMeal+" udm ON udm.id = mf.meal_id").
		Where("udm.user_id = ?", userID)

	var ownFoods []schemas.UserFood
	if err := db.Table(tables.UserFood+" uf").
		Where("uf.id IN (?)", usedFoodIDs).
		Order("uf.name ASC").
		Limit(maxAccessibleFoods).
		Find(&ownFoods).Error; err != nil {
		return nil, err
	}

	var nutriFoods []schemas.UserFood
	if err := db.Table(tables.UserFood+" uf").
		Select("uf.*").
		Joins("INNER JOIN "+tables.NutritionistPatientFood+" npf ON npf.food_id = uf.id").
		Where("npf.patient_id = ?", userID).
		Order("uf.name ASC").
		Limit(maxAccessibleFoods).
		Find(&nutriFoods).Error; err != nil {
		return nil, err
	}

	// ByNutritionist sai do conjunto de prescritos, não da query que trouxe a
	// linha: um alimento prescrito que o usuário já comeu chega pela query de uso.
	nutriFoodIDSet := make(map[uint]bool, len(nutriFoods))
	for _, f := range nutriFoods {
		nutriFoodIDSet[f.ID] = true
	}

	foods := make([]schemas.FoodDTO, 0, len(ownFoods)+len(nutriFoods))
	seen := make(map[uint]bool, len(ownFoods)+len(nutriFoods))

	appendFood := func(f schemas.UserFood) {
		if seen[f.ID] || len(foods) >= maxAccessibleFoods {
			return
		}
		seen[f.ID] = true
		dto := f.ToResponse(1)
		dto.ByNutritionist = nutriFoodIDSet[f.ID]
		foods = append(foods, dto)
	}

	for _, f := range ownFoods {
		appendFood(f)
	}
	for _, f := range nutriFoods {
		appendFood(f)
	}

	sort.SliceStable(foods, func(i, j int) bool {
		return strings.ToLower(foods[i].Name) < strings.ToLower(foods[j].Name)
	})

	if err := attachMealTypes(foods); err != nil {
		return nil, err
	}

	if err := attachUsedMealTypes(userID, foods); err != nil {
		return nil, err
	}

	return foods, nil
}

// attachUsedMealTypes preenche FoodDTO.UsedInMealTypes: as refeições em que o
// próprio usuário já registrou cada alimento, derivadas do histórico
// (MealFood → UserDayMeal.type). Uma única query, sem N+1. É a fonte da tag "do
// paciente", mantida separada da tag do nutri (attachMealTypes).
func attachUsedMealTypes(userID uint, foods []schemas.FoodDTO) error {
	if len(foods) == 0 {
		return nil
	}

	ids := make([]uint, len(foods))
	for i, f := range foods {
		ids[i] = f.ID
	}

	type usageRow struct {
		FoodID uint
		Type   schemas.MealType
	}

	var rows []usageRow
	if err := db.Table(tables.MealFood+" mf").
		Select("DISTINCT mf.food_id AS food_id, udm.type AS type").
		Joins("JOIN "+tables.UserDayMeal+" udm ON udm.id = mf.meal_id").
		Where("udm.user_id = ? AND mf.food_id IN ?", userID, ids).
		Order("udm.type ASC").
		Scan(&rows).Error; err != nil {
		return err
	}

	byFood := make(map[uint][]schemas.MealType, len(foods))
	for _, r := range rows {
		byFood[r.FoodID] = append(byFood[r.FoodID], r.Type)
	}

	for i := range foods {
		if mt, ok := byFood[foods[i].ID]; ok {
			foods[i].UsedInMealTypes = mt
		} else {
			foods[i].UsedInMealTypes = make([]schemas.MealType, 0)
		}
	}

	return nil
}

// attachMealTypes preenche FoodDTO.MealTypes para um conjunto de alimentos com uma
// única query em FoodMealType (WHERE food_id IN (...)), evitando N+1. Alimentos
// sem tag ficam com uma fatia vazia (não nil), para serializarem como [] e não
// null.
func attachMealTypes(foods []schemas.FoodDTO) error {
	if len(foods) == 0 {
		return nil
	}

	ids := make([]uint, len(foods))
	for i, f := range foods {
		ids[i] = f.ID
	}

	var rows []schemas.FoodMealType
	if err := db.Table(tables.FoodMealType).
		Where("food_id IN ?", ids).
		Order("meal_type ASC").
		Find(&rows).Error; err != nil {
		return err
	}

	byFood := make(map[uint][]schemas.MealType, len(foods))
	for _, r := range rows {
		byFood[r.FoodID] = append(byFood[r.FoodID], r.MealType)
	}

	for i := range foods {
		if mt, ok := byFood[foods[i].ID]; ok {
			foods[i].MealTypes = mt
		} else {
			foods[i].MealTypes = make([]schemas.MealType, 0)
		}
	}

	return nil
}

// saveMealFoodsBatch vincula vários alimentos do catálogo a uma refeição de uma
// só vez. Como todo id já existe, não há criação de UserFood — e portanto nem
// conflito de duplicata nem mutação de macros. É tudo-ou-nada: qualquer item
// inválido reprova o lote antes de gravar qualquer coisa.
func saveMealFoodsBatch(userID uint, request AddFoodsToMealRequest) (AddFoodsToMealResponse, error) {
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

	seenID := make(map[uint]bool, len(request.Foods))
	for _, item := range request.Foods {
		if item.ID == 0 || seenID[item.ID] {
			return empty, errBatchInvalidFoodID
		}
		// O teto de quantidade precisa existir aqui: os totais do dia são
		// calories*quantity, e o limite do stepper no frontend é só enfeite.
		if item.Quantity <= 0 || item.Quantity > maxFoodQuantity {
			return empty, errBatchInvalidQuantity
		}
		seenID[item.ID] = true
	}

	mealDay, err := resolveMealDay(request.Day)
	if err != nil {
		return empty, errBatchInvalidDay
	}

	// Autorização: sem isto, um id forjado anexaria o alimento de outro usuário
	// à própria refeição.
	accessible, err := listAccessibleFoods(userID)
	if err != nil {
		return empty, err
	}

	byID := make(map[uint]schemas.FoodDTO, len(accessible))
	for _, food := range accessible {
		byID[food.ID] = food
	}

	for _, item := range request.Foods {
		if _, ok := byID[item.ID]; !ok {
			return empty, errBatchFoodNotFound
		}
	}

	// Fora de transação, de propósito: o refetch de findOrCreateUserDayMeal
	// depende de ler o que uma requisição concorrente acabou de commitar.
	userMeal, err := findOrCreateUserDayMeal(userID, mealDay, request.MealType)
	if err != nil {
		return empty, err
	}

	rows := make([]schemas.MealFood, 0, len(request.Foods))
	foods := make([]schemas.FoodDTO, 0, len(request.Foods))
	for _, item := range request.Foods {
		rows = append(rows, schemas.MealFood{
			MealID:   userMeal.ID,
			FoodID:   item.ID,
			Quantity: item.Quantity,
		})

		food := byID[item.ID]
		food.Quantity = item.Quantity
		foods = append(foods, food)
	}

	// Um único statement para o lote inteiro. Save() num laço não serviria:
	// schemas.MealFood não tem campo de chave primária, então o GORM cai no ramo
	// de Update e — sem clientFoundRows na DSN — gravar a mesma quantidade
	// devolve RowsAffected 0 e o próprio GORM reemite tudo como upsert. Aqui o
	// upsert sobre a PK composta é explícito.
	if err := db.Table(tables.MealFood).
		Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "meal_id"}, {Name: "food_id"}},
			DoUpdates: clause.AssignmentColumns([]string{"quantity"}),
		}).
		Create(&rows).Error; err != nil {
		return empty, err
	}

	return AddFoodsToMealResponse{
		MealId:   userMeal.ID,
		Day:      mealDay.Format("2006-01-02"),
		MealType: request.MealType,
		Foods:    foods,
	}, nil
}

func ListUserFoodsHandler(ctx *gin.Context) {
	authedUser := GetAuthedUser(ctx)
	if authedUser.ID == 0 {
		sendError(ctx, http.StatusUnauthorized, "unauthorized")
		return
	}

	foods, err := listAccessibleFoods(authedUser.ID)
	if err != nil {
		logger.Errorf("error listing user foods: %v", err.Error())
		sendError(ctx, http.StatusInternalServerError, "error listing foods")
		return
	}

	sendSuccess(ctx, foods)
}

func SaveMealFoodsBatchHandler(ctx *gin.Context) {
	request := AddFoodsToMealRequest{}

	if err := ctx.ShouldBindJSON(&request); err != nil {
		sendError(ctx, http.StatusBadRequest, "invalid request body")
		return
	}

	authedUser := GetAuthedUser(ctx)
	if authedUser.ID == 0 {
		sendError(ctx, http.StatusUnauthorized, "unauthorized")
		return
	}

	response, err := saveMealFoodsBatch(authedUser.ID, request)
	if err != nil {
		switch {
		case errors.Is(err, errBatchFoodNotFound):
			sendError(ctx, http.StatusNotFound, err.Error())
		case errors.Is(err, errBatchInvalidMealType),
			errors.Is(err, errBatchNoFoods),
			errors.Is(err, errBatchTooManyFoods),
			errors.Is(err, errBatchInvalidQuantity),
			errors.Is(err, errBatchInvalidFoodID),
			errors.Is(err, errBatchInvalidDay):
			sendError(ctx, http.StatusBadRequest, err.Error())
		default:
			logger.Errorf("error saving meal foods batch: %v", err.Error())
			sendError(ctx, http.StatusInternalServerError, "error saving foods")
		}
		return
	}

	sendSuccess(ctx, response)
}
