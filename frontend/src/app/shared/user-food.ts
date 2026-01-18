export interface UserFood {
  id?: number;
  name: string;
  weight: number;
  calories: number;
  protein: number;
  carbs: number;
  fats: number;
  sort: number;
  userId?: number;
  createdAt: Date;
}