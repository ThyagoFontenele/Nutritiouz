package handler

import (
	"errors"
	"net/http"
	"strconv"

	tables "github.com/ThyagoFontenele/Nutritiouz/db"
	"github.com/ThyagoFontenele/Nutritiouz/schemas"
	"github.com/ThyagoFontenele/Nutritiouz/services"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// Substituições de alimentos: o nutricionista liga alimentos que prescreveu ao
// paciente como substituíveis entre si (carne <-> peixe), e o paciente troca um
// pelo outro na refeição. A ligação é de mão dupla, gravada nos dois sentidos
// em PatientFoodSubstitution, e vale só para aquele paciente.

// maxFoodSubstitutes limita quantos alimentos um POST liga de uma vez. A lista
// de alimentos de um paciente é curta; o teto só barra payload abusivo.
const maxFoodSubstitutes = 50

var (
	errSubstituteNoFoods       = errors.New("foodIds is required")
	errSubstituteTooManyFoods  = errors.New("too many foods")
	errSubstituteInvalidFood   = errors.New("invalid food id")
	errSubstituteSelf          = errors.New("a food cannot be its own substitute")
	errSubstituteNotPrescribed = errors.New("food not found")

	errSwapMealNotFound  = errors.New("meal not found")
	errSwapFoodNotInMeal = errors.New("food not found in meal")
	errSwapNotSubstitute = errors.New("substitute not found")
)

type SubstituteMealFoodRequest struct {
	MealID       uint `json:"mealId"`
	FoodID       uint `json:"foodId"`
	SubstituteID uint `json:"substituteId"`
}

type SubstituteMealFoodResponse struct {
	MealID uint `json:"mealId"`
	// O alimento que saiu da refeição; o front o troca pelo de Food.
	ReplacedFoodID uint `json:"replacedFoodId"`
	// O substituto com a quantidade que ficou gravada.
	Food schemas.FoodDTO `json:"food"`
}

// parseRouteID lê um id numérico da rota. Escreve a resposta de erro e devolve
// ok=false quando o id é inválido.
func parseRouteID(ctx *gin.Context, param, message string) (uint, bool) {
	id, err := strconv.ParseUint(ctx.Param(param), 10, 32)
	if err != nil || id == 0 {
		sendError(ctx, http.StatusBadRequest, message)
		return 0, false
	}
	return uint(id), true
}

// sanitizeSubstituteIDs valida os ids que o nutricionista quer ligar a foodID:
// ao menos um, nenhum zero e nenhum igual ao próprio alimento. Repetidos saem
// sem erro.
func sanitizeSubstituteIDs(foodID uint, ids []uint) ([]uint, error) {
	if len(ids) == 0 {
		return nil, errSubstituteNoFoods
	}
	if len(ids) > maxFoodSubstitutes {
		return nil, errSubstituteTooManyFoods
	}

	seen := make(map[uint]bool, len(ids))
	out := make([]uint, 0, len(ids))
	for _, id := range ids {
		if id == 0 {
			return nil, errSubstituteInvalidFood
		}
		if id == foodID {
			return nil, errSubstituteSelf
		}
		if seen[id] {
			continue
		}
		seen[id] = true
		out = append(out, id)
	}
	return out, nil
}

// prescribedFoodsOf são os alimentos prescritos ao paciente, como subconsulta.
// Mesmo escopo de accessibleFoodIDs: o paciente tem no máximo um nutricionista.
func prescribedFoodsOf(conn *gorm.DB, patientID uint) *gorm.DB {
	return conn.Table(tables.NutritionistPatientFood).
		Select("food_id").
		Where("patient_id = ?", patientID)
}

// allPrescribed confere se todos os ids (sem repetição) são alimentos que o
// nutricionista prescreveu ao paciente. Substituição só liga alimentos daqui:
// são os que o paciente pode registrar e os que o nutricionista vê na lista.
func allPrescribed(conn *gorm.DB, nutritionistID, patientID uint, ids []uint) (bool, error) {
	var n int64
	err := conn.Table(tables.NutritionistPatientFood).
		Where("nutritionist_id = ? AND patient_id = ? AND food_id IN ?", nutritionistID, patientID, ids).
		Distinct("food_id").
		Count(&n).Error
	return n == int64(len(ids)), err
}

// addFoodSubstitutes liga cada id a foodID nos dois sentidos, numa transação.
// Ligação que já existe fica como está, então reenviar não dá erro.
func addFoodSubstitutes(nutritionistID, patientID, foodID uint, ids []uint) error {
	now := services.GetCurrentTime()
	rows := make([]schemas.PatientFoodSubstitution, 0, 2*len(ids))
	for _, id := range ids {
		rows = append(rows,
			schemas.PatientFoodSubstitution{PatientID: patientID, FoodID: foodID, SubstituteID: id, NutritionistID: nutritionistID, CreatedAt: now},
			schemas.PatientFoodSubstitution{PatientID: patientID, FoodID: id, SubstituteID: foodID, NutritionistID: nutritionistID, CreatedAt: now},
		)
	}

	return db.Transaction(func(tx *gorm.DB) error {
		ok, err := allPrescribed(tx, nutritionistID, patientID, append([]uint{foodID}, ids...))
		if err != nil {
			return err
		}
		if !ok {
			return errSubstituteNotPrescribed
		}

		return tx.Table(tables.PatientFoodSubstitution).
			Clauses(clause.OnConflict{DoNothing: true}).
			Create(&rows).Error
	})
}

// removeFoodSubstitute desfaz a ligação entre dois alimentos do paciente, nos
// dois sentidos, num statement só.
func removeFoodSubstitute(patientID, foodID, substituteID uint) error {
	return db.Table(tables.PatientFoodSubstitution).
		Where("patient_id = ? AND ((food_id = ? AND substitute_id = ?) OR (food_id = ? AND substitute_id = ?))",
			patientID, foodID, substituteID, substituteID, foodID).
		Delete(&schemas.PatientFoodSubstitution{}).Error
}

// deleteFoodSubstitutions apaga as ligações em que o alimento aparece, nos dois
// sentidos. Roda quando o alimento sai da prescrição: o UserFood pode continuar
// existindo (está em refeições), mas não pode seguir como substituição.
func deleteFoodSubstitutions(tx *gorm.DB, patientID, foodID uint) error {
	return tx.Table(tables.PatientFoodSubstitution).
		Where("patient_id = ? AND (food_id = ? OR substitute_id = ?)", patientID, foodID, foodID).
		Delete(&schemas.PatientFoodSubstitution{}).Error
}

// deletePatientFoodSubstitutions apaga as substituições que o nutricionista
// definiu para o paciente. Roda na transação do desvínculo, junto com as
// prescrições que elas ligam.
func deletePatientFoodSubstitutions(tx *gorm.DB, nutritionistID, patientID uint) error {
	return tx.Table(tables.PatientFoodSubstitution).
		Where("nutritionist_id = ? AND patient_id = ?", nutritionistID, patientID).
		Delete(&schemas.PatientFoodSubstitution{}).Error
}

// loadSubstituteIDs devolve, para cada alimento pedido, os ids das suas
// substituições no paciente. Uma query só, como attachMealTypes.
func loadSubstituteIDs(patientID uint, foodIDs []uint) (map[uint][]uint, error) {
	byFood := make(map[uint][]uint, len(foodIDs))
	if len(foodIDs) == 0 {
		return byFood, nil
	}

	var rows []schemas.PatientFoodSubstitution
	if err := db.Table(tables.PatientFoodSubstitution).
		Where("patient_id = ? AND food_id IN ?", patientID, foodIDs).
		Order("food_id, substitute_id").
		Find(&rows).Error; err != nil {
		return nil, err
	}

	for _, row := range rows {
		byFood[row.FoodID] = append(byFood[row.FoodID], row.SubstituteID)
	}
	return byFood, nil
}

// attachSubstituteIDs preenche FoodDTO.SubstituteIDs na lista de alimentos que
// o nutricionista vê. Alimento sem substituição fica sem o campo no JSON.
func attachSubstituteIDs(patientID uint, foods []schemas.FoodDTO) error {
	ids := make([]uint, len(foods))
	for i, f := range foods {
		ids[i] = f.ID
	}

	byFood, err := loadSubstituteIDs(patientID, ids)
	if err != nil {
		return err
	}

	for i := range foods {
		foods[i].SubstituteIDs = byFood[foods[i].ID]
	}
	return nil
}

// loadFoodSubstitutes devolve ao paciente as substituições de cada alimento,
// com os dados do substituto para o card. Só entram pares com os dois lados
// ainda prescritos: tirar a prescrição já apaga a ligação, e o filtro cobre uma
// remoção que corra junto com a criação da ligação. Nunca devolve nil.
func loadFoodSubstitutes(patientID uint) ([]schemas.FoodSubstitutesDTO, error) {
	// UserFood e não FoodDTO: as listas de refeição do DTO fazem o GORM logar
	// "unsupported data type" ao montar o Scan.
	var rows []struct {
		SourceID uint
		schemas.UserFood
	}
	if err := db.Table(tables.PatientFoodSubstitution+" pfs").
		Select("pfs.food_id AS source_id, uf.id, uf.name, uf.weight, uf.calories, uf.protein, uf.carbs, uf.fats").
		Joins("JOIN "+tables.UserFood+" uf ON uf.id = pfs.substitute_id").
		Where("pfs.patient_id = ?", patientID).
		Where("pfs.food_id IN (?) AND pfs.substitute_id IN (?)",
			prescribedFoodsOf(db, patientID), prescribedFoodsOf(db, patientID)).
		Order("pfs.food_id, uf.name, uf.id").
		Scan(&rows).Error; err != nil {
		return nil, err
	}

	result := make([]schemas.FoodSubstitutesDTO, 0)
	for _, row := range rows {
		if n := len(result); n == 0 || result[n-1].FoodID != row.SourceID {
			result = append(result, schemas.FoodSubstitutesDTO{FoodID: row.SourceID})
		}

		food := row.UserFood.ToResponse(1)
		food.ByNutritionist = true

		last := &result[len(result)-1]
		last.Substitutes = append(last.Substitutes, food)
	}
	return result, nil
}

// substituteMealFood troca, numa refeição do paciente, um alimento por uma das
// substituições que o nutricionista definiu para ele. As porções passam para o
// substituto; se ele já estiver na refeição, as porções se somam, até o teto de
// maxFoodQuantity. É uma transação só, para a refeição nunca ficar com os dois
// nem sem nenhum.
//
// O alimento que sai não precisa da limpeza de RemoveFoodFromMealHandler: só
// alimento prescrito tem substituição, e prescrito não fica órfão.
func substituteMealFood(userID uint, request SubstituteMealFoodRequest) (SubstituteMealFoodResponse, error) {
	var response SubstituteMealFoodResponse

	err := db.Transaction(func(tx *gorm.DB) error {
		var meal schemas.UserDayMeal
		if err := tx.Table(tables.UserDayMeal).
			Where("id = ? AND user_id = ?", request.MealID, userID).
			First(&meal).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return errSwapMealNotFound
			}
			return err
		}

		// FOR UPDATE: duas trocas do mesmo item ao mesmo tempo não podem ler
		// as duas a quantidade e gravar cada uma o seu substituto.
		var original schemas.MealFood
		if err := tx.Table(tables.MealFood).
			Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("meal_id = ? AND food_id = ?", meal.ID, request.FoodID).
			First(&original).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return errSwapFoodNotInMeal
			}
			return err
		}

		var linked int64
		if err := tx.Table(tables.PatientFoodSubstitution).
			Where("patient_id = ? AND food_id = ? AND substitute_id = ?", userID, request.FoodID, request.SubstituteID).
			Where("substitute_id IN (?)", prescribedFoodsOf(tx, userID)).
			Count(&linked).Error; err != nil {
			return err
		}
		if linked == 0 {
			return errSwapNotSubstitute
		}

		var substitute schemas.UserFood
		if err := tx.Table(tables.UserFood).First(&substitute, request.SubstituteID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return errSwapNotSubstitute
			}
			return err
		}

		if err := tx.Table(tables.MealFood).
			Where("meal_id = ? AND food_id = ?", meal.ID, original.FoodID).
			Delete(&schemas.MealFood{}).Error; err != nil {
			return err
		}

		// Find e não First: o substituto fora da refeição é o caso comum, e o
		// First logaria "record not found" a cada troca.
		quantity := original.Quantity
		var existing []schemas.MealFood
		if err := tx.Table(tables.MealFood).
			Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("meal_id = ? AND food_id = ?", meal.ID, substitute.ID).
			Find(&existing).Error; err != nil {
			return err
		}

		var err error
		if len(existing) > 0 {
			quantity = min(existing[0].Quantity+quantity, maxFoodQuantity)
			// Update explícito pelo mesmo motivo de linkFoodToMeal: MealFood
			// não tem campo de PK, e Save() cairia no upsert do GORM.
			err = tx.Table(tables.MealFood).
				Where("meal_id = ? AND food_id = ?", meal.ID, substitute.ID).
				Update("quantity", quantity).Error
		} else {
			err = tx.Table(tables.MealFood).
				Create(&schemas.MealFood{MealID: meal.ID, FoodID: substitute.ID, Quantity: quantity}).Error
		}
		if err != nil {
			return err
		}

		response = SubstituteMealFoodResponse{
			MealID:         meal.ID,
			ReplacedFoodID: original.FoodID,
			Food:           substitute.ToResponse(quantity),
		}
		response.Food.ByNutritionist = true
		return nil
	})

	return response, err
}

func AddPatientFoodSubstitutesHandler(ctx *gin.Context) {
	nutritionist := GetAuthedNutritionist(ctx)

	patientID, ok := parsePatientID(ctx)
	if !ok {
		return
	}
	foodID, ok := parseRouteID(ctx, "foodId", "invalid food id")
	if !ok {
		return
	}
	if !verifyPatientOwnership(nutritionist.ID, patientID) {
		sendError(ctx, http.StatusNotFound, "patient not found")
		return
	}

	var request schemas.FoodSubstitutesRequest
	if err := ctx.ShouldBindJSON(&request); err != nil {
		sendError(ctx, http.StatusBadRequest, "invalid request body")
		return
	}

	ids, err := sanitizeSubstituteIDs(foodID, request.FoodIDs)
	if err != nil {
		sendError(ctx, http.StatusBadRequest, err.Error())
		return
	}

	if err := addFoodSubstitutes(nutritionist.ID, patientID, foodID, ids); err != nil {
		if errors.Is(err, errSubstituteNotPrescribed) {
			sendError(ctx, http.StatusNotFound, err.Error())
			return
		}
		logger.Errorf("error adding food substitutes: %v", err.Error())
		sendError(ctx, http.StatusInternalServerError, "error saving substitutes")
		return
	}

	byFood, err := loadSubstituteIDs(patientID, []uint{foodID})
	if err != nil {
		logger.Errorf("error loading food substitutes: %v", err.Error())
		sendError(ctx, http.StatusInternalServerError, "error loading substitutes")
		return
	}

	substituteIDs := byFood[foodID]
	if substituteIDs == nil {
		substituteIDs = make([]uint, 0)
	}
	sendSuccess(ctx, schemas.FoodSubstitutesResponse{SubstituteIDs: substituteIDs})
}

func RemovePatientFoodSubstituteHandler(ctx *gin.Context) {
	nutritionist := GetAuthedNutritionist(ctx)

	patientID, ok := parsePatientID(ctx)
	if !ok {
		return
	}
	foodID, ok := parseRouteID(ctx, "foodId", "invalid food id")
	if !ok {
		return
	}
	substituteID, ok := parseRouteID(ctx, "substituteId", "invalid substitute id")
	if !ok {
		return
	}
	if !verifyPatientOwnership(nutritionist.ID, patientID) {
		sendError(ctx, http.StatusNotFound, "patient not found")
		return
	}

	if err := removeFoodSubstitute(patientID, foodID, substituteID); err != nil {
		logger.Errorf("error removing food substitute: %v", err.Error())
		sendError(ctx, http.StatusInternalServerError, "error removing substitute")
		return
	}

	sendSuccess(ctx, gin.H{"message": "substitute removed"})
}

// ListMyFoodSubstitutesHandler devolve ao paciente as substituições que o
// nutricionista definiu. Elas saem no desvínculo, então não confere o vínculo.
func ListMyFoodSubstitutesHandler(ctx *gin.Context) {
	user := GetAuthedUser(ctx)

	substitutes, err := loadFoodSubstitutes(user.ID)
	if err != nil {
		logger.Errorf("error loading food substitutes: %v", err.Error())
		sendError(ctx, http.StatusInternalServerError, "error loading substitutes")
		return
	}

	sendSuccess(ctx, substitutes)
}

func SubstituteMealFoodHandler(ctx *gin.Context) {
	var request SubstituteMealFoodRequest
	if err := ctx.ShouldBindJSON(&request); err != nil {
		sendError(ctx, http.StatusBadRequest, "invalid request body")
		return
	}

	if request.MealID == 0 || request.FoodID == 0 || request.SubstituteID == 0 {
		sendError(ctx, http.StatusBadRequest, "mealId, foodId and substituteId are required")
		return
	}

	user := GetAuthedUser(ctx)

	response, err := substituteMealFood(user.ID, request)
	if err != nil {
		switch {
		case errors.Is(err, errSwapMealNotFound),
			errors.Is(err, errSwapFoodNotInMeal),
			errors.Is(err, errSwapNotSubstitute):
			sendError(ctx, http.StatusNotFound, err.Error())
		default:
			logger.Errorf("error substituting meal food: %v", err.Error())
			sendError(ctx, http.StatusInternalServerError, "error substituting food")
		}
		return
	}

	sendSuccess(ctx, response)
}
