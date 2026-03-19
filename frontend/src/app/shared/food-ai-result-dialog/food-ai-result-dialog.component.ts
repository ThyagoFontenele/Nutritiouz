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

export interface FoodAiResultItem {
  name: string;
  weight: number;
  calories: number;
  protein: number;
  carbs: number;
  fats: number;
  reason: string;
}

export interface FoodAiResultDialogData {
  title: string;
  explanation: string;
  items: FoodAiResultItem[];
  closeLabel?: string;
  closeOnCardClick?: boolean;
  disclaimer?: string;
}

@Component({
  selector: 'app-food-ai-result-dialog',
  imports: [
    MatDialogTitle,
    MatDialogContent,
    MatDialogActions,
    MatButtonModule,
    MatCardModule,
  ],
  templateUrl: './food-ai-result-dialog.component.html',
  styleUrl: './food-ai-result-dialog.component.scss',
})
export class FoodAiResultDialogComponent {
  readonly data = inject<FoodAiResultDialogData>(MAT_DIALOG_DATA);
  readonly #dialogRef = inject(MatDialogRef<FoodAiResultDialogComponent>);

  readonly #defaultDisclaimer = 'A IA pode cometer enganos. Confira as informações nutricionais antes de utilizar.';

  get disclaimer(): string {
    return this.data.disclaimer ?? this.#defaultDisclaimer;
  }

  onCardClick(item: FoodAiResultItem): void {
    if (this.data.closeOnCardClick ?? true) {
      this.select(item);
    }
  }

  select(item: FoodAiResultItem): void {
    this.#dialogRef.close(item);
  }

  close(): void {
    this.#dialogRef.close(null);
  }
}