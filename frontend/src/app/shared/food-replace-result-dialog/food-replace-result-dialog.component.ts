import { Component, inject } from '@angular/core';
import { MatButtonModule } from '@angular/material/button';
import { MAT_DIALOG_DATA, MatDialogActions, MatDialogContent, MatDialogRef, MatDialogTitle } from '@angular/material/dialog';
import { MatCardModule } from '@angular/material/card';
import { MatIconModule } from '@angular/material/icon';
import { FoodReplacement, FoodReplaceResponse } from '../../shared/ai.service';

@Component({
  selector: 'app-food-replace-result-dialog',
  imports: [
    MatDialogTitle,
    MatDialogContent,
    MatDialogActions,
    MatButtonModule,
    MatCardModule,
    MatIconModule
  ],
  templateUrl: './food-replace-result-dialog.component.html',
  styleUrl: './food-replace-result-dialog.component.scss'
})
export class FoodReplaceResultDialogComponent {
  readonly data = inject<FoodReplaceResponse>(MAT_DIALOG_DATA);
  readonly #dialogRef = inject(MatDialogRef<FoodReplaceResultDialogComponent>);

  select(sub: FoodReplacement): void {
    this.#dialogRef.close(sub);
  }

  close(): void {
    this.#dialogRef.close(null);
  }
}
