import { Component, DestroyRef, inject, OnInit, computed, signal, OnDestroy } from '@angular/core';
import { CommonModule } from '@angular/common';
import { FormBuilder, FormControl, ReactiveFormsModule, Validators } from '@angular/forms';
import { toSignal } from '@angular/core/rxjs-interop';
import { MatFormFieldModule } from '@angular/material/form-field';
import { MatInputModule } from '@angular/material/input';
import { MatButtonModule } from '@angular/material/button';
import { MatIconModule } from '@angular/material/icon';
import { MatProgressBarModule } from '@angular/material/progress-bar';
import { MatAutocompleteModule, MatAutocompleteSelectedEvent } from '@angular/material/autocomplete';
import { MatChipsModule } from '@angular/material/chips';
import { MAT_DIALOG_DATA, MatDialogActions, MatDialogContent, MatDialogRef, MatDialogTitle } from '@angular/material/dialog';
import { Observable, of, Subject } from 'rxjs';
import { debounceTime, distinctUntilChanged, switchMap, takeUntil } from 'rxjs/operators';

import { Food } from '../../../shared/food';
import { MealType, MEAL_TYPE_OPTIONS } from '../../../shared/meal-type';
import { NutritionistService } from '../../nutritionist.service';
import { AiService } from '../../../shared/ai.service';
import { SnackbarService } from '../../../shared/snackbar.service';
import { PortionScaler } from '../../../shared/portion-scaler';

export interface NutritionistFoodFormData {
  patientId: number;
  food?: Food;
  /** Refeição já marcada ao criar o alimento com o filtro daquela refeição ativo. */
  mealType?: MealType;
}

@Component({
  selector: 'app-nutritionist-food-form',
  templateUrl: './nutritionist-food-form.component.html',
  styleUrl: './nutritionist-food-form.component.scss',
  imports: [
    CommonModule,
    ReactiveFormsModule,
    MatFormFieldModule,
    MatInputModule,
    MatButtonModule,
    MatIconModule,
    MatProgressBarModule,
    MatDialogContent,
    MatDialogActions,
    MatDialogTitle,
    MatAutocompleteModule,
    MatChipsModule,
  ],
})
export class NutritionistFoodFormComponent implements OnInit, OnDestroy {
  readonly #fb = inject(FormBuilder);
  readonly #nutritionistService = inject(NutritionistService);
  readonly #aiService = inject(AiService);
  readonly #snackbar = inject(SnackbarService);
  readonly #dialogRef = inject(MatDialogRef<NutritionistFoodFormComponent>);
  readonly #data = inject<NutritionistFoodFormData>(MAT_DIALOG_DATA);

  readonly isEditMode = !!this.#data.food;

  readonly mealTypeOptions = MEAL_TYPE_OPTIONS;

  foodForm = this.#fb.group({
    name: new FormControl<string | null>(null, [Validators.required, Validators.minLength(3)]),
    weight: new FormControl<number | null>(null, [Validators.required, Validators.min(1)]),
    // Obrigatório: a refeição filtra a lista de alimentos do paciente e ordena
    // a seleção dele ao registrar aquela refeição.
    mealTypes: new FormControl<MealType[]>(this.#data.mealType ? [this.#data.mealType] : [], {
      nonNullable: true,
      validators: [Validators.required],
    }),
    calories: new FormControl<number | null>({ value: null, disabled: true }, [Validators.required, Validators.min(0)]),
    protein: new FormControl<number | null>({ value: null, disabled: true }, [Validators.required, Validators.min(0)]),
    carbs: new FormControl<number | null>({ value: null, disabled: true }, [Validators.required, Validators.min(0)]),
    fats: new FormControl<number | null>({ value: null, disabled: true }, [Validators.required, Validators.min(0)]),
  });

  // Mudar o peso recalcula os macros da porção escolhida (autocomplete, IA ou
  // o próprio alimento em edição). Público: o template mostra a dica.
  readonly portion = new PortionScaler(this.foodForm.controls, inject(DestroyRef));

  readonly foodName = toSignal(this.foodForm.controls.name.valueChanges, {
    initialValue: this.foodForm.controls.name.value,
  });

  readonly foodWeight = toSignal(this.foodForm.controls.weight.valueChanges, {
    initialValue: this.foodForm.controls.weight.value,
  });

  readonly canFetchNutrients = computed(() => {
    if (this.isEditMode) return false;
    const name = this.foodName();
    const weight = this.foodWeight();
    return !!(name && name.length >= 3 && weight && weight > 0);
  });

  readonly isLoadingNutrients = signal(false);
  readonly fetchedNutrients = signal(false);

  filteredFoods$!: Observable<Food[]>;
  readonly #destroy$ = new Subject<void>();

  ngOnInit(): void {
    if (this.#data.food) {
      const { food } = this.#data;
      this.portion.patch(() => this.foodForm.patchValue({
        name: food.name,
        weight: food.weight,
        mealTypes: food.mealTypes ?? [],
        calories: food.calories,
        protein: food.protein,
        carbs: food.carbs,
        fats: food.fats,
      }));
      this.portion.setBase(food);

      this.foodForm.controls.calories.enable({ emitEvent: false });
      this.foodForm.controls.protein.enable({ emitEvent: false });
      this.foodForm.controls.carbs.enable({ emitEvent: false });
      this.foodForm.controls.fats.enable({ emitEvent: false });
    }

    const nameControl = this.foodForm.controls.name;
    const weightControl = this.foodForm.controls.weight;

    const updateNutrientFields = () => {
      if (this.isEditMode) return;
      const hasName = nameControl.value && nameControl.value.length >= 3;
      const hasWeight = weightControl.value && weightControl.value > 0;

      if (hasName && hasWeight) {
        this.foodForm.controls.calories.enable({ emitEvent: false });
        this.foodForm.controls.protein.enable({ emitEvent: false });
        this.foodForm.controls.carbs.enable({ emitEvent: false });
        this.foodForm.controls.fats.enable({ emitEvent: false });
      } else {
        this.foodForm.controls.calories.disable({ emitEvent: false });
        this.foodForm.controls.protein.disable({ emitEvent: false });
        this.foodForm.controls.carbs.disable({ emitEvent: false });
        this.foodForm.controls.fats.disable({ emitEvent: false });
      }
    };

    nameControl.valueChanges.subscribe(() => updateNutrientFields());
    weightControl.valueChanges.subscribe(() => updateNutrientFields());

    this.filteredFoods$ = nameControl.valueChanges.pipe(
      takeUntil(this.#destroy$),
      debounceTime(300),
      distinctUntilChanged(),
      switchMap(value => {
        if (!value || value.length < 3) return of([]);
        return this.#nutritionistService.searchNutritionistFoods(value);
      }),
    );
  }

  ngOnDestroy(): void {
    this.#destroy$.next();
    this.#destroy$.complete();
  }

  selectFood(event: MatAutocompleteSelectedEvent): void {
    const food: Food = event.option.value;
    this.portion.patch(() => this.foodForm.patchValue({
      name: food.name,
      weight: food.weight,
      calories: food.calories,
      protein: food.protein,
      carbs: food.carbs,
      fats: food.fats,
    }));
    this.portion.setBase(food);
    this.fetchedNutrients.set(true);
  }

  /**
   * A refeição que sobrou marcada não pode ser desmarcada: o chip dela fica não
   * selecionável. Lê o control direto porque o patch da edição não emite.
   */
  isOnlySelectedMealType(type: MealType): boolean {
    const selected = this.foodForm.controls.mealTypes.value;
    return selected.length === 1 && selected[0] === type;
  }

  displayFoodName(food: Food | string): string {
    return typeof food === 'string' ? food : food?.name ?? '';
  }

  save(): void {
    if (!this.foodForm.valid) return;

    const raw = this.foodForm.getRawValue();
    const foodData = {
      name: raw.name!,
      weight: raw.weight!,
      mealTypes: raw.mealTypes,
      calories: raw.calories!,
      protein: raw.protein!,
      carbs: raw.carbs!,
      fats: raw.fats!,
    };

    const patientId = this.#data.patientId;

    if (this.isEditMode) {
      this.#nutritionistService.updatePatientFood(patientId, this.#data.food!.id!, foodData).subscribe({
        next: result => {
          this.#snackbar.open('Alimento atualizado');
          this.#dialogRef.close(result);
        },
        error: () => this.#snackbar.open('Erro ao atualizar alimento'),
      });
    } else {
      this.#nutritionistService.createPatientFood(patientId, foodData).subscribe({
        next: result => {
          this.#snackbar.open('Alimento criado');
          this.#dialogRef.close(result);
        },
        error: () => this.#snackbar.open('Erro ao criar alimento'),
      });
    }
  }

  close(): void {
    this.#dialogRef.close(null);
  }

  preventDecimal(event: KeyboardEvent): void {
    const invalidChars = ['.', ',', 'e', 'E', '+', '-'];
    if (invalidChars.includes(event.key)) {
      event.preventDefault();
    }
  }

  fetchNutrients(): void {
    if (!this.canFetchNutrients()) return;

    this.portion.setBase(null);
    this.portion.patch(() => {
      this.foodForm.controls.calories.setValue(0);
      this.foodForm.controls.protein.setValue(0);
      this.foodForm.controls.carbs.setValue(0);
      this.foodForm.controls.fats.setValue(0);
    });

    this.foodForm.controls.calories.disable();
    this.foodForm.controls.protein.disable();
    this.foodForm.controls.carbs.disable();
    this.foodForm.controls.fats.disable();

    this.isLoadingNutrients.set(true);

    this.#aiService.fetchNutrients(this.foodName()!, this.foodWeight()!).subscribe({
      next: nutrients => {
        this.portion.patch(() => this.foodForm.patchValue({
          calories: nutrients.calories,
          protein: nutrients.protein,
          carbs: nutrients.carbs,
          fats: nutrients.fats,
        }));
        this.portion.setBase(nutrients);
        this.foodForm.controls.calories.enable();
        this.foodForm.controls.protein.enable();
        this.foodForm.controls.carbs.enable();
        this.foodForm.controls.fats.enable();
        this.isLoadingNutrients.set(false);
        this.fetchedNutrients.set(true);
      },
      error: () => {
        this.#snackbar.open('Erro ao buscar nutrientes');
        this.isLoadingNutrients.set(false);
      },
    });
  }
}
