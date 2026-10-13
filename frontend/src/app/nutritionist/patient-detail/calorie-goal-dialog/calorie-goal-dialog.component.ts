import { Component, inject } from '@angular/core';
import { FormControl, ReactiveFormsModule, Validators } from '@angular/forms';
import { MatButtonModule } from '@angular/material/button';
import { MAT_DIALOG_DATA, MatDialogActions, MatDialogContent, MatDialogRef, MatDialogTitle } from '@angular/material/dialog';
import { MatFormFieldModule } from '@angular/material/form-field';
import { MatInputModule } from '@angular/material/input';

export interface CalorieGoalDialogData {
  title: string;
  fieldLabel: string;
  hint: string;
  /** Meta atual, ou `null` quando ainda não há meta. */
  calories: number | null;
}

/** `calories` nulo remove a meta. Cancelar fecha sem valor. */
export interface CalorieGoalDialogResult {
  calories: number | null;
}

/**
 * Define ou remove uma meta de calorias do paciente: a meta do dia ou a de uma
 * refeição, conforme os textos recebidos.
 */
@Component({
  selector: 'app-calorie-goal-dialog',
  imports: [
    ReactiveFormsModule,
    MatDialogTitle,
    MatDialogContent,
    MatDialogActions,
    MatButtonModule,
    MatFormFieldModule,
    MatInputModule,
  ],
  templateUrl: './calorie-goal-dialog.component.html',
  styleUrl: './calorie-goal-dialog.component.scss',
})
export class CalorieGoalDialogComponent {
  readonly #dialogRef = inject(MatDialogRef<CalorieGoalDialogComponent, CalorieGoalDialogResult>);
  readonly data = inject<CalorieGoalDialogData>(MAT_DIALOG_DATA);

  readonly calories = new FormControl<number | null>(this.data.calories, [
    Validators.required,
    Validators.min(1),
    Validators.max(10000),
  ]);

  save(): void {
    if (this.calories.invalid) {
      this.calories.markAsTouched();
      return;
    }
    this.#dialogRef.close({ calories: Math.round(this.calories.value!) });
  }

  remove(): void {
    this.#dialogRef.close({ calories: null });
  }

  cancel(): void {
    this.#dialogRef.close();
  }
}
