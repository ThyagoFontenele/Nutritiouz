import { Component, inject } from '@angular/core';
import { FormsModule } from '@angular/forms';
import { MatButtonModule } from '@angular/material/button';
import { MAT_DIALOG_DATA, MatDialogActions, MatDialogContent, MatDialogRef, MatDialogTitle } from '@angular/material/dialog';
import { MatFormFieldModule } from '@angular/material/form-field';
import { MatInputModule } from '@angular/material/input';

export interface FoodReplaceDialogData {
  foodName?: string;
}

export interface FoodReplaceDialogResult {
  foodName: string;
  reason: string | null;
}

@Component({
  selector: 'app-food-replace-dialog',
  imports: [
    MatDialogTitle,
    MatDialogContent,
    MatDialogActions,
    MatButtonModule,
    MatFormFieldModule,
    MatInputModule,
    FormsModule
  ],
  templateUrl: './food-replace-dialog.component.html',
  styleUrl: './food-replace-dialog.component.scss'
})
export class FoodReplaceDialogComponent {
  readonly data = inject<FoodReplaceDialogData>(MAT_DIALOG_DATA);
  readonly #dialogRef = inject(MatDialogRef<FoodReplaceDialogComponent>);

  foodName = this.data.foodName ?? '';
  reason = '';

  get hasPreFilledName(): boolean {
    return !!this.data.foodName;
  }

  confirm(): void {
    const name = this.foodName.trim();
    if (!name) return;
    this.#dialogRef.close({ foodName: name, reason: this.reason || null } satisfies FoodReplaceDialogResult);
  }

  close(): void {
    this.#dialogRef.close(null);
  }
}
