import { Component, computed, effect, inject, input, model, OnInit, signal } from '@angular/core';
import { FormControl, FormGroup, ReactiveFormsModule, Validators } from '@angular/forms';
import { MatButtonModule } from '@angular/material/button';
import { MatCardModule } from '@angular/material/card';
import { MatDialog } from '@angular/material/dialog';
import { MatAccordion } from '@angular/material/expansion';
import { MatFormFieldModule } from '@angular/material/form-field';
import { MatIconModule } from '@angular/material/icon';
import { MatInputModule } from '@angular/material/input';
import { MatProgressSpinnerModule } from '@angular/material/progress-spinner';

import { Food } from '../../../shared/food';
import { NutritionistService } from '../../nutritionist.service';
import { NutritionistFoodFormComponent, NutritionistFoodFormData } from '../nutritionist-food-form/nutritionist-food-form.component';
import { ConfirmationDialogComponent } from '../../../shared/confirmation-dialog/confirmation-dialog.component';
import { SnackbarService } from '../../../shared/snackbar.service';
import { FoodCardComponent } from '../../../shared/food-card/food-card.component';
import { MealCardComponent } from '../../../shared/meal-card/meal-card.component';
import { MealType, MEAL_TYPE_OPTIONS, mealTypeLabel } from '../../../shared/meal-type';
import { mealCalorieGoal, NutritionGoals, withMealCalorieGoal } from '../../../shared/nutrition-goals';
import { MealNote, mealNoteText, withMealNote } from '../../../shared/meal-note';
import {
  CalorieGoalDialogComponent,
  CalorieGoalDialogData,
  CalorieGoalDialogResult,
} from '../calorie-goal-dialog/calorie-goal-dialog.component';
import { MealNoteDialogComponent, MealNoteDialogData, MealNoteDialogResult } from '../meal-note-dialog/meal-note-dialog.component';

interface PlanMeal {
  type: MealType;
  label: string;
  foods: Food[];
  target: number | null;
  /** Como montar a refeição; `null` quando não há anotação. */
  notes: string | null;
}

/**
 * Aba "Refeições" do paciente: o plano do nutricionista agrupado num card por
 * refeição, igual ao card do diário do paciente. Um alimento aparece em cada
 * card cuja tag ele tem; sem tag, vai para "Sem refeição". É o único lugar dos
 * limites: os macros do dia e o limite de calorias de cada refeição. O limite
 * do dia não se define: é a soma das quatro refeições, calculada no backend.
 * Cada refeição também pode ter uma anotação de como montá-la, salva à parte.
 */
@Component({
  selector: 'app-patient-meals-tab',
  templateUrl: './patient-meals-tab.component.html',
  styleUrl: './patient-meals-tab.component.scss',
  imports: [
    ReactiveFormsModule,
    MatAccordion,
    MatButtonModule,
    MatCardModule,
    MatFormFieldModule,
    MatIconModule,
    MatInputModule,
    MatProgressSpinnerModule,
    FoodCardComponent,
    MealCardComponent,
  ],
})
export class PatientMealsTabComponent implements OnInit {
  readonly #nutritionistService = inject(NutritionistService);
  readonly #dialog = inject(MatDialog);
  readonly #snackbar = inject(SnackbarService);

  patientId = input.required<number>();
  goals = model.required<NutritionGoals>();

  foods = signal<Food[]>([]);
  mealNotes = signal<MealNote[]>([]);
  loading = signal(true);
  savingGoals = signal(false);
  savingNote = signal(false);

  readonly meals = computed<PlanMeal[]>(() => MEAL_TYPE_OPTIONS.map(option => {
    const foods = this.foods().filter(food => food.mealTypes?.includes(option.value));
    return {
      type: option.value,
      label: option.label,
      foods,
      target: mealCalorieGoal(this.goals(), option.value),
      notes: mealNoteText(this.mealNotes(), option.value),
    };
  }));

  /**
   * Soma dos limites das refeições que já têm limite. Os alimentos não entram:
   * são opções que o paciente pode escolher, não o que ele tem que comer.
   */
  readonly mealGoalsTotal = computed(() => this.goals().meals.reduce((total, meal) => total + meal.calories, 0));

  readonly mealTypesCount = MEAL_TYPE_OPTIONS.length;

  readonly untaggedFoods = computed(() => this.foods().filter(food => !food.mealTypes?.length));

  readonly macroForm = new FormGroup({
    protein: new FormControl<number | null>(null, [Validators.min(1), Validators.max(1000)]),
    carbs: new FormControl<number | null>(null, [Validators.min(1), Validators.max(1000)]),
    fats: new FormControl<number | null>(null, [Validators.min(1), Validators.max(1000)]),
  });

  constructor() {
    // Acompanha as metas salvas, sem atropelar o que o nutricionista está
    // digitando: salvar a meta de uma refeição não apaga macros não salvos.
    effect(() => {
      const goals = this.goals();
      if (this.macroForm.dirty) return;
      this.macroForm.reset({ protein: goals.protein, carbs: goals.carbs, fats: goals.fats });
    });
  }

  ngOnInit(): void {
    this.loadFoods();
    this.loadMealNotes();
  }

  loadFoods(): void {
    this.loading.set(true);
    this.#nutritionistService.listPatientFoods(this.patientId()).subscribe({
      next: foods => {
        this.foods.set(foods);
        this.loading.set(false);
      },
      error: () => {
        this.#snackbar.open('Erro ao carregar alimentos');
        this.loading.set(false);
      },
    });
  }

  loadMealNotes(): void {
    this.#nutritionistService.listPatientMealNotes(this.patientId()).subscribe({
      next: notes => this.mealNotes.set(notes),
      error: () => this.#snackbar.open('Erro ao carregar anotações das refeições'),
    });
  }

  saveMacros(): void {
    if (this.macroForm.invalid) return;

    const { protein, carbs, fats } = this.macroForm.getRawValue();
    // Só fica pristine depois de salvar: se o PUT falhar, o Salvar continua
    // habilitado para tentar de novo.
    this.#saveGoals(
      { ...this.goals(), protein: this.#gramsOrNull(protein), carbs: this.#gramsOrNull(carbs), fats: this.#gramsOrNull(fats) },
      'Macronutrientes salvos',
      () => this.macroForm.markAsPristine(),
    );
  }

  openMealGoalDialog(event: MouseEvent, meal: PlanMeal): void {
    event.stopPropagation();
    event.preventDefault();

    const dialogRef = this.#dialog.open<CalorieGoalDialogComponent, CalorieGoalDialogData, CalorieGoalDialogResult>(
      CalorieGoalDialogComponent,
      {
        width: '400px',
        data: {
          title: `Limite de calorias do ${meal.label}`,
          fieldLabel: 'Calorias da refeição',
          hint: 'O paciente vê o limite no card da refeição. Com as quatro refeições preenchidas, a soma vira o limite do dia.',
          calories: meal.target,
        },
      },
    );

    dialogRef.afterClosed().subscribe(result => {
      if (!result) return;
      this.#saveGoals(
        withMealCalorieGoal(this.goals(), meal.type, result.calories),
        result.calories === null ? 'Limite removido' : 'Limite salvo',
      );
    });
  }

  openMealNoteDialog(event: MouseEvent, meal: PlanMeal): void {
    event.stopPropagation();
    event.preventDefault();

    const dialogRef = this.#dialog.open<MealNoteDialogComponent, MealNoteDialogData, MealNoteDialogResult>(
      MealNoteDialogComponent,
      {
        width: '520px',
        maxWidth: '95vw',
        // Fechar por clique fora perderia o texto digitado; só os botões fecham.
        disableClose: true,
        data: { mealLabel: meal.label, notes: meal.notes },
      },
    );

    dialogRef.afterClosed().subscribe(result => {
      if (!result) return;

      this.savingNote.set(true);
      this.#nutritionistService.savePatientMealNote(this.patientId(), meal.type, result.notes).subscribe({
        next: saved => {
          this.mealNotes.update(notes => withMealNote(notes, meal.type, saved.notes));
          this.savingNote.set(false);
          this.#snackbar.open(saved.notes ? 'Anotação salva' : 'Anotação removida');
        },
        error: () => {
          this.savingNote.set(false);
          this.#snackbar.open('Erro ao salvar anotação');
        },
      });
    });
  }

  /** Cria um alimento já marcado com a refeição do card em que o botão está. */
  openAddDialog(event: MouseEvent, mealType: MealType, card: MealCardComponent): void {
    event.stopPropagation();
    event.preventDefault();
    card.open();

    const dialogRef = this.#dialog.open(NutritionistFoodFormComponent, {
      width: '460px',
      data: { patientId: this.patientId(), mealType } satisfies NutritionistFoodFormData,
    });

    dialogRef.afterClosed().subscribe((food: Food | null) => {
      if (food) {
        this.foods.update(foods => [food, ...foods]);
      }
    });
  }

  openEditDialog(food: Food): void {
    const dialogRef = this.#dialog.open(NutritionistFoodFormComponent, {
      width: '460px',
      data: { patientId: this.patientId(), food } satisfies NutritionistFoodFormData,
    });

    dialogRef.afterClosed().subscribe((updated: Food | null) => {
      if (updated) {
        this.#replaceFood(updated);
      }
    });
  }

  /**
   * Dentro de um card, remover tira o alimento só daquela refeição. Se era a
   * última refeição dele (ou se ele não tem nenhuma), o alimento sai do plano.
   */
  confirmRemove(food: Food, mealType: MealType | null): void {
    const otherMeals = (food.mealTypes ?? []).filter(type => type !== mealType);
    const removeFromMealOnly = mealType !== null && otherMeals.length > 0;
    const mealLabel = mealType !== null ? mealTypeLabel(mealType) : '';

    const dialogRef = this.#dialog.open(ConfirmationDialogComponent, {
      data: removeFromMealOnly
        ? {
          title: `Remover do ${mealLabel}`,
          message: `<p>Deseja remover <strong>${food.name}</strong> do ${mealLabel}?</p>`
            + `<p>Ele continua em: ${otherMeals.map(mealTypeLabel).join(', ')}.</p>`,
          confirmText: 'Remover',
          closeText: 'Cancelar',
        }
        : {
          title: 'Remover alimento',
          message: `<p>Deseja remover <strong>${food.name}</strong> do plano?</p>`,
          confirmText: 'Remover',
          closeText: 'Cancelar',
        },
      width: '400px',
    });

    dialogRef.afterClosed().subscribe(confirmed => {
      if (!confirmed) return;

      if (removeFromMealOnly) {
        this.#removeMealTag(food, otherMeals);
      } else {
        this.#deleteFood(food);
      }
    });
  }

  #removeMealTag(food: Food, mealTypes: MealType[]): void {
    const payload = {
      name: food.name,
      weight: food.weight,
      calories: food.calories,
      protein: food.protein,
      carbs: food.carbs,
      fats: food.fats,
      mealTypes,
    };

    this.#nutritionistService.updatePatientFood(this.patientId(), food.id!, payload).subscribe({
      next: updated => {
        this.#replaceFood(updated);
        this.#snackbar.open('Alimento removido da refeição');
      },
      error: () => this.#snackbar.open('Erro ao remover alimento'),
    });
  }

  #deleteFood(food: Food): void {
    this.#nutritionistService.deletePatientFood(this.patientId(), food.id!).subscribe({
      next: () => {
        this.foods.update(foods => foods.filter(f => f.id !== food.id));
        this.#snackbar.open('Alimento removido');
      },
      error: () => this.#snackbar.open('Erro ao remover alimento'),
    });
  }

  #replaceFood(updated: Food): void {
    this.foods.update(foods => foods.map(f => f.id === updated.id ? updated : f));
  }

  /** `onSaved` roda antes de as metas mudarem, para o effect do form enxergar o estado novo. */
  #saveGoals(goals: NutritionGoals, successMessage: string, onSaved?: () => void): void {
    // O limite do dia é calculado no backend; não vai no corpo.
    const payload = { protein: goals.protein, carbs: goals.carbs, fats: goals.fats, meals: goals.meals };
    this.savingGoals.set(true);
    this.#nutritionistService.savePatientGoals(this.patientId(), payload).subscribe({
      next: saved => {
        onSaved?.();
        this.goals.set(saved);
        this.savingGoals.set(false);
        this.#snackbar.open(successMessage);
      },
      error: () => {
        this.savingGoals.set(false);
        this.#snackbar.open('Erro ao salvar');
      },
    });
  }

  /** Campo vazio (ou zero) quer dizer "não definido". */
  #gramsOrNull(value: number | null): number | null {
    return value ? Math.round(value) : null;
  }
}
