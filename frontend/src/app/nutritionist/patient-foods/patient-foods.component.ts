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

/**
 * Alimentos que o nutricionista cadastra para o paciente: opções que ele pode
 * escolher ao registrar as refeições, não uma refeição montada. Cada alimento
 * mostra as tags das refeições em que se encaixa, e os chips filtram a lista
 * por elas. Abre pelo card Alimentos da aba Refeições, e o voltar retorna para
 * essa aba.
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
        this.foods.update(foods => foods.map(f => f.id === updated.id ? updated : f));
      }
    });
  }

  confirmDelete(food: Food): void {
    const dialogRef = this.#dialog.open(ConfirmationDialogComponent, {
      data: {
        title: 'Remover alimento',
        message: `<p>Deseja remover <strong>${food.name}</strong> dos alimentos do paciente?</p>`,
        confirmText: 'Remover',
        closeText: 'Cancelar',
      },
      width: '400px',
    });

    dialogRef.afterClosed().subscribe(confirmed => {
      if (!confirmed) return;

      this.#nutritionistService.deletePatientFood(this.#patientId, food.id!).subscribe({
        next: () => {
          this.foods.update(foods => foods.filter(f => f.id !== food.id));
          this.#snackbar.open('Alimento removido');
        },
        error: () => this.#snackbar.open('Erro ao remover alimento'),
      });
    });
  }
}
