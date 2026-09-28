import { Component, DestroyRef, inject, OnInit, computed, signal, OnDestroy } from '@angular/core';
import { CommonModule } from '@angular/common';
import { FormBuilder, FormControl, ReactiveFormsModule, Validators } from '@angular/forms';
import { toSignal } from '@angular/core/rxjs-interop';
import { MatCardModule } from '@angular/material/card';
import { MatFormFieldModule } from '@angular/material/form-field';
import { MatInputModule } from '@angular/material/input';
import { MatButtonModule } from '@angular/material/button';
import { MatIconModule } from '@angular/material/icon';
import { MatSelectModule } from '@angular/material/select';
import { MatDatepickerModule } from '@angular/material/datepicker';
import { MatProgressBarModule } from '@angular/material/progress-bar';
import { MatAutocompleteModule, MatAutocompleteSelectedEvent, MatAutocompleteTrigger } from '@angular/material/autocomplete';
import { MAT_DIALOG_DATA } from '@angular/material/dialog';
import { Observable, of, Subject } from 'rxjs';
import { debounceTime, distinctUntilChanged, switchMap, takeUntil } from 'rxjs/operators';
import { Food } from '../../../shared/food';

import { UserMealService } from '../../user-meal.service';
import { SnackbarService } from '../../../shared/snackbar.service';
import { MatDialogActions, MatDialogContent, MatDialogRef, MatDialogTitle } from '@angular/material/dialog';
import { UserMealForm } from './user-meal-form';
import { UserMealStore } from '../../../shared/user-meal.store';
import { AiService } from '../../../shared/ai.service';
import { UserMealFood } from '../../../shared/user-meal-food';
import { MealType } from '../../../shared/meal-type';
import { FoodForm } from '../../../shared/food-form';
import { PortionScaler } from '../../../shared/portion-scaler';

interface UserMealFormDialogData {
  food?: Food;
  day: string;
  mealId?: number;
  mealType?: MealType;
};

@Component({
  selector: 'app-user-meal-form',
  imports: [
    CommonModule,
    ReactiveFormsModule,
    MatCardModule,
    MatFormFieldModule,
    MatInputModule,
    MatButtonModule,
    MatIconModule,
    MatSelectModule,
    MatDatepickerModule,
    MatProgressBarModule,
    MatDialogContent,
    MatDialogActions,
    MatDialogTitle,
    MatAutocompleteModule
  ],
  templateUrl: './user-meal-form.component.html',
  styleUrls: ['./user-meal-form.component.scss']
})
export class UserMealFormComponent implements OnInit, OnDestroy {
  readonly #fb = inject(FormBuilder);
  readonly #userMealService = inject(UserMealService);
  readonly #snackbar = inject(SnackbarService);
  readonly #aiService = inject(AiService);
  readonly #dialogRef = inject(MatDialogRef<UserMealFormComponent>);
  readonly #data = inject<UserMealFormDialogData>(MAT_DIALOG_DATA, { optional: true });

  readonly mealStore = inject(UserMealStore);

  // Só é edição quando o alimento já existe no banco. Os fluxos de IA (foto,
  // sugestão, substituição) passam um food com id 0 apenas para pré-preencher.
  readonly isEditMode = !!this.#data?.food?.id;

  mealForm = this.#fb.group<UserMealForm>({
    mealType: new FormControl(null, [Validators.required]),
    food: this.#fb.group<FoodForm>({
      id: new FormControl<number | null>(null),
      name: new FormControl<string | null>(null, [Validators.required, Validators.minLength(3)]),
      weight: new FormControl<number | null>(null, [Validators.required, Validators.min(1)]),
      calories: new FormControl<number | null>({ value: null, disabled: true }, [Validators.required, Validators.min(0)]),
      protein: new FormControl<number | null>({ value: null, disabled: true }, [Validators.required, Validators.min(0)]),
      carbs: new FormControl<number | null>({ value: null, disabled: true }, [Validators.required, Validators.min(0)]),
      fats: new FormControl<number | null>({ value: null, disabled: true }, [Validators.required, Validators.min(0)]),
      quantity: new FormControl<number | null>(1),
    })
  });

  // Mudar o peso recalcula os macros da porção escolhida (autocomplete, IA ou
  // o próprio item em edição). Público: o template mostra a dica.
  readonly portion = new PortionScaler({
    weight: this.mealForm.controls.food.controls.weight,
    calories: this.mealForm.controls.food.controls.calories,
    protein: this.mealForm.controls.food.controls.protein!,
    carbs: this.mealForm.controls.food.controls.carbs!,
    fats: this.mealForm.controls.food.controls.fats!,
  }, inject(DestroyRef));

  readonly foodName = toSignal(this.mealForm.controls.food.controls.name.valueChanges, {
    initialValue: this.mealForm.controls.food.controls.name.value
  });

  readonly foodWeight = toSignal(this.mealForm.controls.food.controls.weight.valueChanges, {
    initialValue: this.mealForm.controls.food.controls.weight.value
  });

  readonly canFetchNutrients = computed(() => {
    if (this.isEditMode) return false; // Desabilita AI no modo de edição

    const name = this.foodName();
    const weight = this.foodWeight();
    return !!(name && name.length >= 3 && weight && weight > 0);
  });

  readonly isLoadingNutrients = signal(false);
  readonly fetchedNutrients = signal(false);

  selectedFoodId: number | null = null;

  filteredFoods$!: Observable<Food[]>;
  readonly #destroy$ = new Subject<void>();

  ngOnInit(): void {
    if (this.#data?.mealType) {
      this.mealForm.patchValue({ mealType: this.#data.mealType });
    }

    if (this.#data?.food) {
      const { food, mealType } = this.#data;

      this.portion.patch(() => this.mealForm.patchValue({
        mealType: mealType,
        food: {
          id: food.id,
          name: food.name,
          weight: food.weight,
          calories: food.calories,
          protein: food.protein,
          carbs: food.carbs,
          fats: food.fats,
          quantity: food.quantity || 1
        }
      }));
      this.portion.setBase(food);

      // Habilitar campos de nutrientes já preenchidos
      const foodGroup = this.mealForm.get('food');
      foodGroup?.get('calories')?.enable({ emitEvent: false });
      foodGroup?.get('protein')?.enable({ emitEvent: false });
      foodGroup?.get('carbs')?.enable({ emitEvent: false });
      foodGroup?.get('fats')?.enable({ emitEvent: false });
    }

    const foodGroup = this.mealForm.get('food');
    const nameControl = foodGroup?.get('name');
    const weightControl = foodGroup?.get('weight');
    const caloriesControl = foodGroup?.get('calories');
    const proteinControl = foodGroup?.get('protein');
    const carbsControl = foodGroup?.get('carbs');
    const fatsControl = foodGroup?.get('fats');

    const updateNutrientFields = () => {
      if (this.isEditMode) {
        return;
      }

      const hasName = nameControl?.value && nameControl.value.length >= 3;
      const hasWeight = weightControl?.value && weightControl.value > 0;

      if (hasName && hasWeight) {
        caloriesControl?.enable({ emitEvent: false });
        proteinControl?.enable({ emitEvent: false });
        carbsControl?.enable({ emitEvent: false });
        fatsControl?.enable({ emitEvent: false });
      } else {
        caloriesControl?.disable({ emitEvent: false });
        proteinControl?.disable({ emitEvent: false });
        carbsControl?.disable({ emitEvent: false });
        fatsControl?.disable({ emitEvent: false });
      }
    };

    nameControl?.valueChanges.subscribe(() => updateNutrientFields());
    weightControl?.valueChanges.subscribe(() => updateNutrientFields());

    this.filteredFoods$ = this.mealForm.controls.food.controls.name.valueChanges.pipe(
      takeUntil(this.#destroy$),
      debounceTime(300),
      distinctUntilChanged(),
      switchMap(value => {
        if (!value || value.length < 3) return of([]);
        return this.#userMealService.searchFood(value);
      })
    );
  }

  ngOnDestroy(): void {
    this.#destroy$.next();
    this.#destroy$.complete();
  }

  selectFood(event: MatAutocompleteSelectedEvent): void {
    const food: Food = event.option.value;
    this.selectedFoodId = food.id ?? null;
    this.portion.patch(() => this.mealForm.controls.food.patchValue(food));
    this.portion.setBase(food);
    this.fetchedNutrients.set(true);
  }

  onFoodNameInput(): void {
    this.selectedFoodId = null;
  }

  displayFoodName(food: Food | string): string {
    return typeof food === 'string' ? food : food?.name ?? '';
  }

  save(): void {
    if (!this.mealForm.valid) {
      return;
    }

    const foodFormValue = this.mealForm.controls.food.getRawValue();

    const userMealFood: UserMealFood = {
      day: this.#data?.day,
      mealType: this.mealForm.controls.mealType.value!,
      food: {
        id: this.isEditMode && this.#data?.food ? this.#data.food.id! : (this.selectedFoodId ?? 0),
        name: foodFormValue.name!,
        weight: foodFormValue.weight!,
        calories: foodFormValue.calories!,
        protein: foodFormValue.protein!,
        carbs: foodFormValue.carbs!,
        fats: foodFormValue.fats!,
        quantity: foodFormValue.quantity!
      }
    };

    this.#userMealService.saveFood(userMealFood).subscribe({
      next: res => {
        this.#snackbar.open('Salvo com sucesso');

        // A porção nova tomou o lugar do item nesta refeição (ver saveMealFood).
        if (res.replacedFoodId && res.mealId) {
          this.mealStore.removeFood(res.mealId, res.replacedFoodId);
        }

        if (this.isEditMode && this.#data?.mealType && userMealFood.food.id == res.food.id) {
          this.mealStore.updateFood(this.#data!.mealType!, res.food);
          this.#dialogRef.close();
          return
        } 

        this.mealStore.addFood(res, res.food);
        this.#dialogRef.close();
      },  
      error: e => {
        if (e.error.errorCode != 500) {
          this.#snackbar.open(e.error.message);
          return;
        }

        this.#snackbar.open('Erro ao salvar refeição', 'Tentar novamente')
          .onAction()
          .subscribe(() => this.save());
      }
    });
  }

  close(): void {
    this.#dialogRef.close();
  }

  preventDecimal(event: KeyboardEvent): void {
    const invalidChars = ['.', ',', 'e', 'E', '+', '-'];
    if (invalidChars.includes(event.key)) {
      event.preventDefault();
    }
  }

  fetchNutrients(): void {
    if (!this.canFetchNutrients()) {
      return;
    }

    const foodGroup = this.mealForm.get('food');
    const caloriesControl = foodGroup?.get('calories');
    const proteinControl = foodGroup?.get('protein');
    const carbsControl = foodGroup?.get('carbs');
    const fatsControl = foodGroup?.get('fats');

    this.portion.setBase(null);
    this.portion.patch(() => {
      caloriesControl?.setValue(0);
      proteinControl?.setValue(0);
      carbsControl?.setValue(0);
      fatsControl?.setValue(0);
    });

    caloriesControl?.disable();
    proteinControl?.disable();
    carbsControl?.disable();
    fatsControl?.disable();

    this.isLoadingNutrients.set(true);


    this.#aiService.fetchNutrients(this.foodName()!, this.foodWeight()!).subscribe({
      next: (nutrients) => {
        this.portion.patch(() => this.mealForm.patchValue({ food: nutrients }));
        this.portion.setBase(nutrients);
        caloriesControl?.enable();
        proteinControl?.enable();
        carbsControl?.enable();
        fatsControl?.enable();
        this.isLoadingNutrients.set(false);
        this.fetchedNutrients.set(true);
      },
      error: () => {
        this.#snackbar.open('Erro ao buscar nutrientes');
        this.isLoadingNutrients.set(false);
      }
    });
  }

  closeAutocomplete(trigger: MatAutocompleteTrigger): void {
    setTimeout(() => trigger.closePanel(), 300);
  }
}
