import { Component, inject, input, OnInit, signal } from '@angular/core';
import { MatButtonModule } from '@angular/material/button';
import { MatCardModule } from '@angular/material/card';
import { MatDialog } from '@angular/material/dialog';
import { MatIconModule } from '@angular/material/icon';
import { MatMenuModule } from '@angular/material/menu';
import { MatProgressSpinnerModule } from '@angular/material/progress-spinner';

import { Food } from '../../../shared/food';
import { NutritionistService } from '../../nutritionist.service';
import { NutritionistFoodFormComponent } from '../nutritionist-food-form/nutritionist-food-form.component';
import { ConfirmationDialogComponent } from '../../../shared/confirmation-dialog/confirmation-dialog.component';
import { SnackbarService } from '../../../shared/snackbar.service';

@Component({
  selector: 'app-patient-foods-tab',
  templateUrl: './patient-foods-tab.component.html',
  styleUrl: './patient-foods-tab.component.scss',
  imports: [
    MatButtonModule,
    MatCardModule,
    MatIconModule,
    MatMenuModule,
    MatProgressSpinnerModule,
  ],
})
export class PatientFoodsTabComponent implements OnInit {
  readonly #nutritionistService = inject(NutritionistService);
  readonly #dialog = inject(MatDialog);
  readonly #snackbar = inject(SnackbarService);

  patientId = input.required<number>();
  foods = signal<Food[]>([]);
  loading = signal(true);

  ngOnInit(): void {
    this.loadFoods();
  }

  loadFoods(): void {
    this.loading.set(true);
    this.#nutritionistService.listPatientFoods(this.patientId()).subscribe({
      next: foods => {
        this.foods.set(foods ?? []);
        this.loading.set(false);
      },
      error: () => {
        this.#snackbar.open('Erro ao carregar alimentos');
        this.loading.set(false);
      },
    });
  }

  openAddDialog(): void {
    const dialogRef = this.#dialog.open(NutritionistFoodFormComponent, {
      width: '460px',
      data: { patientId: this.patientId() },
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
      data: { patientId: this.patientId(), food },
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
        message: `<p>Deseja remover <strong>${food.name}</strong>?</p>`,
        confirmText: 'Remover',
        closeText: 'Cancelar',
      },
      width: '400px',
    });

    dialogRef.afterClosed().subscribe(confirmed => {
      if (!confirmed) return;

      this.#nutritionistService.deletePatientFood(this.patientId(), food.id!).subscribe({
        next: () => {
          this.foods.update(foods => foods.filter(f => f.id !== food.id));
          this.#snackbar.open('Alimento removido');
        },
        error: () => {
          this.#snackbar.open('Erro ao remover alimento');
        },
      });
    });
  }
}
