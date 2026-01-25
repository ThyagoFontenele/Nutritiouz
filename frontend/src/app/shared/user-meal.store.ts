import { Injectable, computed, signal } from '@angular/core';
import { MealType } from './meal-type';
import { UserMeal } from '../user/user-meal';
import { Food } from './food';

export interface UserMealState {
  meals: UserMeal[];
  loading: boolean;
  error: string | null;
}

@Injectable({
  providedIn: 'root'
})
export class UserMealStore {
  // State
  private readonly state = signal<UserMealState>({
    meals: [],
    loading: false,
    error: null
  });

  // Selectors
  readonly meals = computed(() => this.state().meals);
  readonly loading = computed(() => this.state().loading);
  readonly error = computed(() => this.state().error);

  readonly totalCalories = computed(() => {
    return this.state().meals.reduce((total, meal) => {
      return total + meal.foods.reduce((mealTotal, food) => {
        return mealTotal + (food.calories * (food.quantity ?? 1));
      }, 0);
    }, 0);
  });

  // Actions
  setMeals(meals: UserMeal[]): void {
    this.state.update(state => ({
      ...state,
      meals: meals.map(meal => ({
        ...meal,
        label: this.formatMealLabel(meal.type),
        calories: this.calculateMealCalories(meal)
      })),
      loading: false,
      error: null
    }));
  }

  addFood(mealType: MealType, food: Food): void {
    this.state.update(state => {
      const meals = [...state.meals];
      const mealIndex = meals.findIndex(m => m.type === mealType);

      if (mealIndex !== -1) {
        const meal = { ...meals[mealIndex] };
        meal.foods = [...meal.foods, food];
        meal.calories = this.calculateMealCalories(meal);
        meals[mealIndex] = meal;
      } else {
        // Criar nova refeição se não existir
        const newMeal: UserMeal = {
          id: Date.now(), // ID temporário
          type: mealType,
          label: this.formatMealLabel(mealType),
          foods: [food],
          calories: food.calories * (food.quantity ?? 1),
          day: new Date().toISOString().split('T')[0] as unknown as Date // Apenas a data atual
        };
        meals.push(newMeal);
      }

      return {
        ...state,
        meals,
        error: null
      };
    });
  }

  removeFood(mealId: number, foodId: number): void {
    this.state.update(state => {
      const meals = state.meals.map(meal => {
        if (meal.id === mealId) {
          const foods = meal.foods.filter(f => f.id !== foodId);
          return {
            ...meal,
            foods,
            calories: this.calculateMealCalories({ ...meal, foods })
          };
        }
        return meal;
      });

      return {
        ...state,
        meals: meals.filter(m => m.foods.length > 0),
        error: null
      };
    });
  }

  removeMeal(mealId: number): void {
    this.state.update(state => ({
      ...state,
      meals: state.meals.filter(m => m.id !== mealId),
      error: null
    }));
  }

  setLoading(loading: boolean): void {
    this.state.update(state => ({ ...state, loading }));
  }

  setError(error: string | null): void {
    this.state.update(state => ({ ...state, error, loading: false }));
  }

  reset(): void {
    this.state.set({
      meals: [],
      loading: false,
      error: null
    });
  }

  // Helper methods
  private calculateMealCalories(meal: UserMeal): number {
    return meal.foods.reduce((total, food) => {
      return total + (food.calories * (food.quantity ?? 1));
    }, 0);
  }

  private formatMealLabel(type: MealType): string {
    switch (type) {
      case MealType.Breakfast:
        return 'Café da manhã';
      case MealType.Lunch:
        return 'Almoço';
      case MealType.Dinner:
        return 'Jantar';
      default:
        return 'Lanche';
    }
  }
}
