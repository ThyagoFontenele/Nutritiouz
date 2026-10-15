import { Component, computed, effect, inject, input, model, OnInit, signal } from '@angular/core';
import { FormControl, FormGroup, ReactiveFormsModule, Validators } from '@angular/forms';
import { RouterLink } from '@angular/router';
import { MatButtonModule } from '@angular/material/button';
import { MatCardModule } from '@angular/material/card';
import { MatDialog } from '@angular/material/dialog';
import { MatAccordion } from '@angular/material/expansion';
import { MatFormFieldModule } from '@angular/material/form-field';
import { MatIconModule } from '@angular/material/icon';
import { MatInputModule } from '@angular/material/input';

import { NutritionistService } from '../../nutritionist.service';
import { SnackbarService } from '../../../shared/snackbar.service';
import { MealCardComponent } from '../../../shared/meal-card/meal-card.component';
import { MealType, MEAL_TYPE_OPTIONS } from '../../../shared/meal-type';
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
  target: number | null;
  /** Como montar a refeição; `null` quando não há anotação. */
  notes: string | null;
}

/**
 * Aba "Refeições" do paciente: a configuração geral do plano. É o único lugar
 * dos limites: os macros do dia e o limite de calorias de cada refeição, num
 * card por refeição (o mesmo do diário do paciente, sem expandir). O limite do
 * dia não se define: é a soma das quatro refeições, calculada no backend. Cada
 * refeição também pode ter uma anotação de como montá-la, salva à parte. Os
 * alimentos do paciente ficam numa tela própria, aberta pelo card Alimentos.
 */
@Component({
  selector: 'app-patient-meals-tab',
  templateUrl: './patient-meals-tab.component.html',
  styleUrl: './patient-meals-tab.component.scss',
  imports: [
    ReactiveFormsModule,
    RouterLink,
    MatAccordion,
    MatButtonModule,
    MatCardModule,
    MatFormFieldModule,
    MatIconModule,
    MatInputModule,
    MealCardComponent,
  ],
})
export class PatientMealsTabComponent implements OnInit {
  readonly #nutritionistService = inject(NutritionistService);
  readonly #dialog = inject(MatDialog);
  readonly #snackbar = inject(SnackbarService);

  patientId = input.required<number>();
  goals = model.required<NutritionGoals>();

  mealNotes = signal<MealNote[]>([]);
  savingGoals = signal(false);
  savingNote = signal(false);

  readonly meals = computed<PlanMeal[]>(() => MEAL_TYPE_OPTIONS.map(option => ({
    type: option.value,
    label: option.label,
    target: mealCalorieGoal(this.goals(), option.value),
    notes: mealNoteText(this.mealNotes(), option.value),
  })));

  /** Soma dos limites das refeições que já têm limite. */
  readonly mealGoalsTotal = computed(() => this.goals().meals.reduce((total, meal) => total + meal.calories, 0));

  readonly mealTypesCount = MEAL_TYPE_OPTIONS.length;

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
    this.loadMealNotes();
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
