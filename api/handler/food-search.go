package handler

import (
	"net/http"
	"sort"
	"strings"
	"time"

	tables "github.com/ThyagoFontenele/Nutritiouz/db"
	"github.com/ThyagoFontenele/Nutritiouz/schemas"
	"github.com/gin-gonic/gin"
)

const (
	// Quantas sugestões o autocomplete mostra.
	maxFoodSearchResults = 5
	// Teto de candidatos lidos do banco antes de agrupar. Um termo curto como
	// "arr" casa com muitas variações do mesmo alimento; o limite só evita ler
	// o catálogo inteiro.
	maxFoodSearchCandidates = 200
)

// foodSearchCandidate é um alimento que casa com o termo, com o que decide
// qual variação representa o nome e em que ordem ele aparece.
type foodSearchCandidate struct {
	food       schemas.UserFood
	uses       int64
	lastUsed   time.Time
	prescribed bool
}

// foodUsageRow é o uso de um alimento nas refeições do usuário.
type foodUsageRow struct {
	FoodID   uint
	Uses     int64
	LastUsed time.Time
}

func SearchUserFoodHandler(ctx *gin.Context) {
	query := strings.TrimSpace(ctx.Query("q"))
	if len(query) < 3 {
		sendError(ctx, http.StatusBadRequest, "query must be at least 3 characters")
		return
	}

	authedUser := GetAuthedUser(ctx)

	foods, err := searchAccessibleFoods(authedUser.ID, query)
	if err != nil {
		logger.Errorf("error searching foods: %v", err.Error())
		sendError(ctx, http.StatusInternalServerError, "error searching foods")
		return
	}

	sendSuccess(ctx, foods)
}

// searchAccessibleFoods busca, entre os alimentos que o usuário pode usar,
// os que casam com o termo, com UMA sugestão por nome. O registro por foto,
// por texto e o cadastro manual criam uma linha para cada porção ("Arroz
// branco" 150g, 140g, 160g...); sem agrupar, as variações do mesmo alimento
// ocupam todas as vagas do autocomplete.
//
// O escopo é o mesmo de listAccessibleFoods: os que o usuário já comeu (pelo
// histórico) e os que o nutricionista prescreveu. created_by não entra, por
// ser polimórfico (ver o comentário de listAccessibleFoods).
func searchAccessibleFoods(userID uint, query string) ([]schemas.FoodDTO, error) {
	like := "%" + query + "%"

	var usage []foodUsageRow
	if err := db.Table(tables.MealFood+" mf").
		Select("mf.food_id AS food_id, COUNT(*) AS uses, MAX(udm.day) AS last_used").
		Joins("JOIN "+tables.UserDayMeal+" udm ON udm.id = mf.meal_id").
		Joins("JOIN "+tables.UserFood+" uf ON uf.id = mf.food_id").
		Where("udm.user_id = ? AND uf.name LIKE ?", userID, like).
		Group("mf.food_id").
		Order("uses DESC").
		Limit(maxFoodSearchCandidates).
		Scan(&usage).Error; err != nil {
		return nil, err
	}

	usageByID := make(map[uint]foodUsageRow, len(usage))
	ids := make([]uint, 0, len(usage))
	for _, row := range usage {
		usageByID[row.FoodID] = row
		ids = append(ids, row.FoodID)
	}

	var eaten []schemas.UserFood
	if len(ids) > 0 {
		if err := db.Table(tables.UserFood).Where("id IN ?", ids).Find(&eaten).Error; err != nil {
			return nil, err
		}
	}

	var prescribed []schemas.UserFood
	if err := db.Table(tables.UserFood+" uf").
		Select("uf.*").
		Joins("INNER JOIN "+tables.NutritionistPatientFood+" npf ON npf.food_id = uf.id").
		Where("npf.patient_id = ? AND uf.name LIKE ?", userID, like).
		Limit(maxFoodSearchCandidates).
		Find(&prescribed).Error; err != nil {
		return nil, err
	}

	candidates := make(map[uint]*foodSearchCandidate, len(eaten)+len(prescribed))
	for _, food := range eaten {
		row := usageByID[food.ID]
		candidates[food.ID] = &foodSearchCandidate{food: food, uses: row.Uses, lastUsed: row.LastUsed}
	}
	for _, food := range prescribed {
		if c, ok := candidates[food.ID]; ok {
			c.prescribed = true
			continue
		}
		candidates[food.ID] = &foodSearchCandidate{food: food, prescribed: true}
	}

	list := make([]foodSearchCandidate, 0, len(candidates))
	for _, c := range candidates {
		list = append(list, *c)
	}

	return groupFoodSearchResults(list, query, maxFoodSearchResults), nil
}

// groupFoodSearchResults deixa uma variação por nome e ordena as sugestões.
//
// Representante de cada nome: o prescrito pelo nutricionista (é o que ele quer
// que o paciente use), depois o mais usado, depois o usado mais recentemente.
// Ordem das sugestões: nomes que começam com o termo antes dos que só o
// contêm ("arro" traz "Arroz..." antes de "Feijão com arroz"), depois o uso.
func groupFoodSearchResults(candidates []foodSearchCandidate, query string, limit int) []schemas.FoodDTO {
	best := make(map[string]foodSearchCandidate, len(candidates))
	for _, c := range candidates {
		key := normalizeFoodName(c.food.Name)
		current, ok := best[key]
		if !ok || betterFoodVariant(c, current) {
			best[key] = c
		}
	}

	groups := make([]foodSearchCandidate, 0, len(best))
	for _, c := range best {
		groups = append(groups, c)
	}

	term := normalizeFoodName(query)
	sort.Slice(groups, func(i, j int) bool {
		a, b := groups[i], groups[j]
		aPrefix := strings.HasPrefix(normalizeFoodName(a.food.Name), term)
		bPrefix := strings.HasPrefix(normalizeFoodName(b.food.Name), term)
		if aPrefix != bPrefix {
			return aPrefix
		}
		if a.uses != b.uses {
			return a.uses > b.uses
		}
		return normalizeFoodName(a.food.Name) < normalizeFoodName(b.food.Name)
	})

	if len(groups) > limit {
		groups = groups[:limit]
	}

	foods := make([]schemas.FoodDTO, 0, len(groups))
	for _, c := range groups {
		dto := c.food.ToResponse(1)
		dto.ByNutritionist = c.prescribed
		foods = append(foods, dto)
	}
	return foods
}

// betterFoodVariant diz se a é uma variação melhor que b para representar o
// nome. O desempate final pelo id deixa o resultado estável.
func betterFoodVariant(a, b foodSearchCandidate) bool {
	if a.prescribed != b.prescribed {
		return a.prescribed
	}
	if a.uses != b.uses {
		return a.uses > b.uses
	}
	if !a.lastUsed.Equal(b.lastUsed) {
		return a.lastUsed.After(b.lastUsed)
	}
	return a.food.ID > b.food.ID
}

// normalizeFoodName agrupa nomes que só diferem em maiúsculas e espaços
// ("Arroz branco", "arroz  branco ").
func normalizeFoodName(name string) string {
	return strings.ToLower(strings.Join(strings.Fields(name), " "))
}
