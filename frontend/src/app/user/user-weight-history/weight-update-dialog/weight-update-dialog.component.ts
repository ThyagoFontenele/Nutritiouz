import { Component, computed, inject, signal } from '@angular/core';
import { toSignal } from '@angular/core/rxjs-interop';
import { FormControl, ReactiveFormsModule, Validators } from '@angular/forms';
import { MatButtonModule } from '@angular/material/button';
import { MatDialogActions, MatDialogContent, MatDialogRef, MatDialogTitle } from '@angular/material/dialog';
import { MatFormFieldModule } from '@angular/material/form-field';
import { MatInputModule } from '@angular/material/input';

import { AppContext } from '../../../app-context';
import { UserDataCalculatorService } from '../../../shared/calorie-calculator.service';
import { SnackbarService } from '../../../shared/snackbar.service';
import { User } from '../../user';
import { UserService } from '../../user.service';

const caloriesFormat = new Intl.NumberFormat('pt-BR');

/**
 * Atualiza só o peso, direto do histórico, sem passar pela edição do perfil.
 * A meta calórica é recalculada com o novo peso, como a edição do perfil faz.
 * Fecha com o usuário atualizado; cancelar fecha sem valor.
 */
@Component({
  selector: 'app-weight-update-dialog',
  imports: [
    ReactiveFormsModule,
    MatDialogTitle,
    MatDialogContent,
    MatDialogActions,
    MatButtonModule,
    MatFormFieldModule,
    MatInputModule,
  ],
  templateUrl: './weight-update-dialog.component.html',
  styleUrl: './weight-update-dialog.component.scss',
})
export class WeightUpdateDialogComponent {
  readonly #dialogRef = inject(MatDialogRef<WeightUpdateDialogComponent, User>);
  readonly #app = inject(AppContext);
  readonly #userService = inject(UserService);
  readonly #calculator = inject(UserDataCalculatorService);
  readonly #snackbar = inject(SnackbarService);

  readonly currentWeight = this.#app.user?.weight ?? null;
  readonly currentGoal = this.#app.user?.caloriesBurned ?? 0;

  readonly weight = new FormControl<number | null>(this.currentWeight, [
    Validators.required,
    Validators.min(1),
    Validators.max(500),
  ]);
  readonly #weightValue = toSignal(this.weight.valueChanges, { initialValue: this.weight.value });

  readonly saving = signal(false);

  /** Meta com o peso digitado; mantém a atual se faltar dado do perfil para o cálculo. */
  readonly newGoal = computed(() => {
    const weight = this.#weightValue();
    const user = this.#app.user;
    if (!weight || weight <= 0 || !user?.height || !user.birthDate || !user.gender || !user.activityLevel) {
      return this.currentGoal;
    }

    const age = this.#calculator.calculateAge(new Date(user.birthDate));
    return this.#calculator.calculateDailyCalories({
      weight,
      height: user.height,
      age,
      gender: user.gender,
      activityLevel: user.activityLevel,
    });
  });

  readonly goalChanged = computed(() => this.currentGoal > 0 && this.newGoal() !== this.currentGoal);

  readonly canSave = computed(() => {
    const weight = this.#weightValue();
    return !this.saving() && weight != null && weight >= 1 && weight <= 500 && weight !== this.currentWeight;
  });

  formatCalories(kcal: number): string {
    return caloriesFormat.format(kcal);
  }

  save(): void {
    const weight = this.weight.value;
    if (!this.canSave() || weight == null) {
      return;
    }

    this.saving.set(true);
    this.#userService.updateWeight({ weight, caloriesBurned: this.newGoal() }).subscribe({
      next: (user) => {
        this.#app.setUser(user);
        this.#snackbar.open('Peso atualizado');
        this.#dialogRef.close(user);
      },
      error: () => {
        this.saving.set(false);
        this.#snackbar.open('Erro ao atualizar o peso. Tente novamente.');
      },
    });
  }

  cancel(): void {
    this.#dialogRef.close();
  }
}
