import { Component, inject } from '@angular/core';
import { MatButtonModule } from '@angular/material/button';
import { MAT_DIALOG_DATA, MatDialogActions, MatDialogClose, MatDialogContent, MatDialogTitle } from '@angular/material/dialog';

export interface MealNoteViewDialogData {
  /** Nome da refeição, para o título. */
  mealLabel: string;
  notes: string;
}

/**
 * Mostra ao paciente, só para leitura, a anotação do nutricionista sobre como
 * montar a refeição. O texto sai como foi escrito, com as quebras de linha.
 */
@Component({
  selector: 'app-meal-note-view-dialog',
  imports: [MatDialogTitle, MatDialogContent, MatDialogActions, MatDialogClose, MatButtonModule],
  templateUrl: './meal-note-view-dialog.component.html',
  styleUrl: './meal-note-view-dialog.component.scss',
})
export class MealNoteViewDialogComponent {
  readonly data = inject<MealNoteViewDialogData>(MAT_DIALOG_DATA);
}
