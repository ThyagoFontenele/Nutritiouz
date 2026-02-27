import { Component, inject } from '@angular/core';
import { FormsModule } from '@angular/forms';
import { MatButtonModule } from '@angular/material/button';
import { MAT_DIALOG_DATA, MatDialogActions, MatDialogContent, MatDialogRef, MatDialogTitle } from '@angular/material/dialog';
import { MatFormFieldModule } from '@angular/material/form-field';
import { MatInputModule } from '@angular/material/input';

export interface FoodReplaceDialogData {
  foodName: string;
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

  reason = '';

  confirm(): void {
    this.#dialogRef.close({ reason: this.reason || null });
  }

  close(): void {
    this.#dialogRef.close(null);
  }
}
