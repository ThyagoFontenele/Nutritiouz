import { Component, inject } from '@angular/core';
import { MatButtonModule } from '@angular/material/button';
import {
  MAT_DIALOG_DATA,
  MatDialogActions,
  MatDialogContent,
  MatDialogRef,
  MatDialogTitle,
} from '@angular/material/dialog';
import { MatCardModule } from '@angular/material/card';
import { MatIconModule } from '@angular/material/icon';
import { FoodSuggestion, FoodSuggestResponse } from '../../shared/ai.service';

@Component({
  selector: 'app-food-suggest-result-dialog',
  imports: [
    MatDialogTitle,
    MatDialogContent,
    MatDialogActions,
    MatButtonModule,
    MatCardModule,
    MatIconModule,
  ],
  templateUrl: './food-suggest-result-dialog.component.html',
  styleUrl: './food-suggest-result-dialog.component.scss',
})
export class FoodSuggestResultDialogComponent {
  readonly data = inject<FoodSuggestResponse>(MAT_DIALOG_DATA);
  readonly #dialogRef = inject(MatDialogRef<FoodSuggestResultDialogComponent>);

  select(suggestion: FoodSuggestion): void {
    console.log(suggestion);
    this.#dialogRef.close(suggestion);
  }

  close(): void {
    this.#dialogRef.close(null);
  }
}
