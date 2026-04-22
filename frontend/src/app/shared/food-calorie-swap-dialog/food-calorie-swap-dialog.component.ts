import { Component, inject } from '@angular/core';
import { FormsModule } from '@angular/forms';
import { MatButtonModule } from '@angular/material/button';
import {
  MAT_DIALOG_DATA,
  MatDialogActions,
  MatDialogContent,
  MatDialogRef,
  MatDialogTitle,
} from '@angular/material/dialog';
import { MatFormFieldModule } from '@angular/material/form-field';
import { MatInputModule } from '@angular/material/input';
import { MatIconModule } from '@angular/material/icon';

export interface FoodCalorieSwapDialogData {
  sourceName?: string;
  sourceWeight?: number;
  sourceCalories?: number;
}

export interface FoodCalorieSwapDialogResult {
  sourceName: string;
  sourceWeight: number;
  sourceCalories: number;
  targetName: string;
}

@Component({
  selector: 'app-food-calorie-swap-dialog',
  imports: [
    MatDialogTitle,
    MatDialogContent,
    MatDialogActions,
    MatButtonModule,
    MatFormFieldModule,
    MatInputModule,
    MatIconModule,
    FormsModule,
  ],
  templateUrl: './food-calorie-swap-dialog.component.html',
  styleUrl: './food-calorie-swap-dialog.component.scss',
})
export class FoodCalorieSwapDialogComponent {
  readonly data = inject<FoodCalorieSwapDialogData>(MAT_DIALOG_DATA);
  readonly #dialogRef = inject(MatDialogRef<FoodCalorieSwapDialogComponent>);

  sourceName = this.data.sourceName ?? '';
  sourceWeight = this.data.sourceWeight ?? null;
  sourceCalories = this.data.sourceCalories ?? null;
  targetName = '';

  get isValid(): boolean {
    return (
      !!this.sourceName.trim() &&
      !!this.sourceWeight &&
      this.sourceWeight > 0 &&
      !!this.sourceCalories &&
      this.sourceCalories > 0 &&
      !!this.targetName.trim()
    );
  }

  confirm(): void {
    if (!this.isValid) return;

    this.#dialogRef.close({
      sourceName: this.sourceName.trim(),
      sourceWeight: this.sourceWeight!,
      sourceCalories: this.sourceCalories!,
      targetName: this.targetName.trim(),
    } satisfies FoodCalorieSwapDialogResult);
  }

  close(): void {
    this.#dialogRef.close(null);
  }
}
