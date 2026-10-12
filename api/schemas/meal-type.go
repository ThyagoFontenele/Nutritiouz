package schemas

import "encoding/json"

type MealType uint8

const (
	MealTypeBreakfast MealType = 1
	MealTypeLunch     MealType = 2
	MealTypeSnack     MealType = 3
	MealTypeDinner    MealType = 4
)

// MealTypeCount é quantos tipos de refeição existem. Atualize junto com o enum:
// o limite de calorias do dia só existe quando todas têm limite.
const MealTypeCount = 4

// MealTypeList é usado nos DTOs para carregar várias tags de refeição. Existe
// porque MealType é uint8: um []MealType é um []byte, e o encoding/json serializa
// []byte como string base64 — não como array de números. Este tipo força a
// serialização (e a leitura) como um array JSON de inteiros, e nunca emite null.
type MealTypeList []MealType

func (l MealTypeList) MarshalJSON() ([]byte, error) {
	nums := make([]int, len(l))
	for i, mt := range l {
		nums[i] = int(mt)
	}
	return json.Marshal(nums)
}

func (l *MealTypeList) UnmarshalJSON(data []byte) error {
	var nums []int
	if err := json.Unmarshal(data, &nums); err != nil {
		return err
	}
	out := make(MealTypeList, len(nums))
	for i, n := range nums {
		out[i] = MealType(n)
	}
	*l = out
	return nil
}
