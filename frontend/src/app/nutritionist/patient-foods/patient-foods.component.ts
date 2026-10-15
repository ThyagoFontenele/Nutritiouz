import { Component, computed, inject, OnInit, signal } from '@angular/core';
import { ActivatedRoute } from '@angular/router';
import { MatButtonModule } from '@angular/material/button';
import { MatChipsModule } from '@angular/material/chips';
import { MatDialog } from '@angular/material/dialog';
import { MatIconModule } from '@angular/material/icon';
import { MatProgressSpinnerModule } from '@angular/material/progress-spinner';

import { Food } from '../../shared/food';
import { NutritionistService } from '../nutritionist.service';
import {
  NutritionistFoodFormComponent,
  NutritionistFoodFormData,
} from '../patient-detail/nutritionist-food-form/nutritionist-food-form.component';
import { ConfirmationDialogComponent } from '../../shared/confirmation-dialog/confirmation-dialog.component';
import { SnackbarService } from '../../shared/snackbar.service';
import { FoodCardComponent } from '../../shared/food-card/food-card.component';
import { NutritiouzToolbarComponent } from '../../shared/nutritiouz-toolbar/nutritiouz-toolbar.component';
import { MealType, MEAL_TYPE_OPTIONS } from '../../shared/meal-type';
import {
  FoodSubstitutesResponse,
  linkSubstitutes,
  unlinkSubstitutes,
  withoutFood,
} from '../../shared/food-substitution';
import {
  FoodSubstitutesDialogComponent,
  FoodSubstitutesDialogData,
} from './food-substitutes-dialog/food-substitutes-dialog.component';

/**
 * Alimentos que o nutricionista cadastra para o paciente: opções que ele pode
 * escolher ao registrar as refeições, não uma refeição montada. Cada alimento
 * mostra as tags das refeições em que se encaixa, e os chips filtram a lista
 * por elas. Cada um mostra também as substituições: outros alimentos da lista
 * que o paciente pode usar no lugar dele, ligados nos dois sentidos. Abre pelo
 * card Alimentos da aba Refeições, e o voltar retorna para essa aba.
 */
@Component({
  selector: 'app-patient-foods',
  templateUrl: './patient-foods.component.html',
  styleUrl: './patient-foods.component.scss',
  imports: [
    MatButtonModule,
    MatChipsModule,
    MatIconModule,
    MatProgressSpinnerModule,
    FoodCardComponent,
    NutritiouzToolbarComponent,
  ],
})
export class PatientFoodsComponent implements OnInit {
  readonly #route = inject(ActivatedRoute);
  readonly #nutritionistService = inject(NutritionistService);
  readonly #dialog = inject(MatDialog);
  readonly #snackbar = inject(SnackbarService);

  readonly #patientId = Number(this.#route.snapshot.paramMap.get('id'));

  readonly patientName = signal('');
  foods = signal<Food[]>([]);
  loading = signal(true);

  readonly mealTypeOptions = MEAL_TYPE_OPTIONS;
  /** Chips selecionados; nenhum chip marcado não filtra a lista. */
  mealTypeFilter = signal<MealType[]>([]);

  /** Mostra o alimento se ele tiver ao menos uma das refeições marcadas. */
  readonly filteredFoods = computed(() => {
    const filter = this.mealTypeFilter();
    if (filter.length === 0) return this.foods();
    return this.foods().filter(food => food.mealTypes?.some(type => filter.includes(type)));
  });

  readonly #collator = new Intl.Collator('pt-BR', { sensitivity: 'base' });

  /** id do alimento -> os alimentos ligados a ele, em ordem alfabética. */
  readonly substitutesByFood = computed(() => {
    const byId = new Map(this.foods().map(food => [food.id, food]));
    const result = new Map<number, Food[]>();
    for (const food of this.foods()) {
      if (food.id === undefined || !food.substituteIds?.length) continue;
      const substitutes = food.substituteIds
        .map(id => byId.get(id))
        .filter((substitute): substitute is Food => substitute !== undefined)
        .sort((a, b) => this.#collator.compare(a.name, b.name));
      result.set(food.id, substitutes);
    }
    return result;
  });

  ngOnInit(): void {
    this.#nutritionistService.getPatient(this.#patientId).subscribe({
      next: patient => this.patientName.set(patient.name ?? ''),
      error: () => this.#snackbar.open('Erro ao carregar dados do paciente'),
    });

    this.loadFoods();
  }

  loadFoods(): void {
    this.loading.set(true);
    this.#nutritionistService.listPatientFoods(this.#patientId).subscribe({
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

  /** Com o filtro de uma refeição só, o alimento novo já vem marcado com ela. */
  openAddDialog(): void {
    const filter = this.mealTypeFilter();
    const dialogRef = this.#dialog.open(NutritionistFoodFormComponent, {
      width: '460px',
      data: {
        patientId: this.#patientId,
        mealType: filter.length === 1 ? filter[0] : undefined,
      } satisfies NutritionistFoodFormData,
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
      data: { patientId: this.#patientId, food } satisfies NutritionistFoodFormData,
    });

    dialogRef.afterClosed().subscribe((updated: Food | null) => {
      if (updated) {
        // A resposta da edição não traz as substituições, que não mudam nela.
        this.foods.update(foods => foods.map(f => f.id === updated.id ? { ...updated, substituteIds: f.substituteIds } : f));
      }
    });
  }

  /** Só oferece os alimentos que ainda não estão ligados a este. */
  openSubstitutesDialog(food: Food): void {
    const linked = new Set(food.substituteIds ?? []);
    const candidates = this.foods().filter(other => other.id !== food.id && other.id !== undefined && !linked.has(other.id));

    const dialogRef = this.#dialog.open(FoodSubstitutesDialogComponent, {
      width: '520px',
      data: { patientId: this.#patientId, food, candidates } satisfies FoodSubstitutesDialogData,
    });

    dialogRef.afterClosed().subscribe((response?: FoodSubstitutesResponse) => {
      if (response) {
        this.foods.update(foods => linkSubstitutes(foods, food.id!, response.substituteIds));
      }
    });
  }

  removeSubstitute(food: Food, substitute: Food): void {
    this.#nutritionistService.removePatientFoodSubstitute(this.#patientId, food.id!, substitute.id!).subscribe({
      next: () => {
        this.foods.update(foods => unlinkSubstitutes(foods, food.id!, substitute.id!));
        this.#snackbar.open('Substituição removida');
      },
      error: () => this.#snackbar.open('Erro ao remover substituição'),
    });
  }

  confirmDelete(food: Food): void {
    const substitutesNote = food.substituteIds?.length
      ? '<p>As substituições ligadas a ele também saem.</p>'
      : '';
    const dialogRef = this.#dialog.open(ConfirmationDialogComponent, {
      data: {
        title: 'Remover alimento',
        message: `<p>Deseja remover <strong>${food.name}</strong> dos alimentos do paciente?</p>${substitutesNote}`,
        confirmText: 'Remover',
        closeText: 'Cancelar',
      },
      width: '400px',
    });

    dialogRef.afterClosed().subscribe(confirmed => {
      if (!confirmed) return;

      this.#nutritionistService.deletePatientFood(this.#patientId, food.id!).subscribe({
        next: () => {
          this.foods.update(foods => withoutFood(foods, food.id!));
          this.#snackbar.open('Alimento removido');
        },
        error: () => this.#snackbar.open('Erro ao remover alimento'),
      });
    });
  }
}
