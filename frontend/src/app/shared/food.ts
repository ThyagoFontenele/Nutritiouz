export interface Food {
  id?: number;
  name: string;
  weight: number;
  calories: number;
  protein: number;
  carbs: number;
  fats: number;
  quantity?: number;
  byNutritionist?: boolean;
}
