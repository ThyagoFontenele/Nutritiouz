import { Injectable, computed, signal } from '@angular/core';
import { MealType } from './meal-type';
import { UserMeal } from '../user/user-meal';
import { Food } from './food';
import { UserMealFood } from './user-meal-food';

export interface UserMealState {
  meals: UserMeal[];
  loading: boolean;
  error: string | null;
}

@Injectable({
  providedIn: 'root'
})
export class UserMealStore {
  readonly #state = signal<UserMealState>({
    meals: [],
    loading: false,
    error: null
  });

  readonly meals = computed(() => this.#state().meals.sort((a, b) => a.type - b.type));
  readonly loading = computed(() => this.#state().loading);
  readonly error = computed(() => this.#state().error);

  readonly totalCalories = computed(() => {
    return this.#state().meals.reduce((total, meal) => {
      return total + meal.foods.reduce((mealTotal, food) => {
        return mealTotal + (food.calories * (food.quantity || 1));
      }, 0);
    }, 0);
  });

  readonly totalProteins = computed(() => {
    return this.#state().meals.reduce((total, meal) => {
      return total + meal.foods.reduce((mealTotal, food) => {
        return mealTotal + (food.protein * (food.quantity || 1));
      }, 0);
    }, 0);
  });

  readonly totalFats = computed(() => {
    return this.#state().meals.reduce((total, meal) => {
      return total + meal.foods.reduce((mealTotal, food) => {
        return mealTotal + (food.fats * (food.quantity || 1));
      }, 0);
    }, 0);
  });

  readonly totalCarbs = computed(() => {
    return this.#state().meals.reduce((total, meal) => {
      return total + meal.foods.reduce((mealTotal, food) => {
        return mealTotal + (food.carbs * (food.quantity || 1));
      }, 0);
    }, 0);
  });

  setMeals(meals: UserMeal[]): void {
    this.#state.update(state => ({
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

  addFood(mealFood: UserMealFood, food: Food): void {
    this.#state.update(state => {
      const meals = [...state.meals];
      const mealIndex = meals.findIndex(m => m.type === mealFood.mealType);

      if (mealIndex !== -1) {
        const meal = { ...meals[mealIndex] };
        const existingFoodIndex = meals[mealIndex].foods.findIndex(f => f.id === food.id);
        
        if (existingFoodIndex !== -1) {
          meal.foods.splice(existingFoodIndex, 1, food);
        } else {
          meal.foods = [...meal.foods, food];
        }
        
        meal.calories = this.calculateMealCalories(meal);
        meals[mealIndex] = meal;
      } else {
        const newMeal: UserMeal = {
          id: mealFood.mealId,
          type: mealFood.mealType,
          label: this.formatMealLabel(mealFood.mealType),
          foods: [food],
          calories: food.calories * (food.quantity || 1),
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

  /**
   * Registra vários alimentos numa refeição de uma vez, espelhando a resposta de
   * `POST /meal/food/batch`.
   *
   * Existe em vez de chamar `addFood` em laço por três motivos: é uma única
   * atualização de estado, não usa `splice` sobre o array de foods que o
   * snapshot anterior ainda referencia, e recebe o `day` explicitamente —
   * `addFood` assume hoje quando precisa criar a refeição, o que estaria errado
   * ao editar ontem.
   */
  addFoods(mealType: MealType, mealId: number, day: string, foods: Food[]): void {
    if (foods.length === 0) {
      return;
    }

    this.#state.update(state => {
      const meals = [...state.meals];
      const mealIndex = meals.findIndex(m => m.type === mealType);

      if (mealIndex === -1) {
        const newMeal: UserMeal = {
          id: mealId,
          type: mealType,
          label: this.formatMealLabel(mealType),
          foods: [...foods],
          calories: 0,
          day: day as unknown as Date // A store guarda a data como string YYYY-MM-DD
        };
        newMeal.calories = this.calculateMealCalories(newMeal);
        meals.push(newMeal);

        return { ...state, meals, error: null };
      }

      const incoming = new Map<number, Food>();
      for (const food of foods) {
        if (food.id !== undefined) {
          incoming.set(food.id, food);
        }
      }

      const meal = { ...meals[mealIndex] };
      const replaced = meal.foods.map(food => {
        const updated = food.id === undefined ? undefined : incoming.get(food.id);
        return updated ?? food;
      });
      const added = foods.filter(food => !meal.foods.some(existing => existing.id === food.id));

      meal.foods = [...replaced, ...added];
      meal.calories = this.calculateMealCalories(meal);
      meals[mealIndex] = meal;

      return { ...state, meals, error: null };
    });
  }

  /**
   * Troca um alimento da refeição por outro, no mesmo lugar, espelhando
   * `POST /meal/food/substitute`. Se o novo já estava na refeição, a linha
   * antiga dele sai: a resposta já traz as porções somadas.
   */
  replaceFood(mealId: number, replacedFoodId: number, food: Food): void {
    this.#state.update(state => ({
      ...state,
      meals: state.meals.map(meal => {
        if (meal.id !== mealId) {
          return meal;
        }

        const updated = {
          ...meal,
          foods: meal.foods
            .filter(existing => existing.id !== food.id)
            .map(existing => existing.id === replacedFoodId ? food : existing),
        };
        updated.calories = this.calculateMealCalories(updated);
        return updated;
      }),
      error: null,
    }));
  }

  removeFood(mealId: number, foodId: number): void {
    this.#state.update(state => {
      const meals =  state.meals;
      const mealIndex = meals.findIndex(m => m.id === mealId);
      const meal = meals[mealIndex];
      const foodIndex = meal.foods.findIndex(f => f.id === foodId);
      meal.calories = meal.calories - (meal.foods[foodIndex].calories * (meal.foods[foodIndex].quantity || 1));
      meal.foods.splice(foodIndex, 1);

      return {
        ...state,
        meals: meals,
        error: null
      };
    });
  }

  updateFood(mealType: MealType, updatedFood: Food): void {
    this.#state.update(state => {
      const meals =  state.meals;
      const mealIndex = meals.findIndex(m => m.type === mealType);
      const meal = meals[mealIndex];
      const foodIndex = meal.foods.findIndex(f => f.id === updatedFood.id);
      meal.foods[foodIndex] = updatedFood;
      meal.calories = this.calculateMealCalories(meal);

      return {
        ...state,
        meals,
        error: null
      };
    });
  }

  removeMeal(mealId: number): void {
    this.#state.update(state => ({
      ...state,
      meals: state.meals.filter(m => m.id !== mealId),
      error: null
    }));
  }

  setLoading(loading: boolean): void {
    this.#state.update(state => ({ ...state, loading }));
  }

  setError(error: string | null): void {
    this.#state.update(state => ({ ...state, error, loading: false }));
  }

  reset(): void {
    this.#state.set({
      meals: [],
      loading: false,
      error: null
    });
  }

  private calculateMealCalories(meal: UserMeal): number {
    return meal.foods.reduce((total, food) => {
      return total + (food.calories * (food.quantity || 1));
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
