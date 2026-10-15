import { Component, computed, inject } from '@angular/core';
import { toSignal } from '@angular/core/rxjs-interop';
import { FormControl, ReactiveFormsModule, Validators } from '@angular/forms';
import { MatButtonModule } from '@angular/material/button';
import { MAT_DIALOG_DATA, MatDialogActions, MatDialogContent, MatDialogRef, MatDialogTitle } from '@angular/material/dialog';
import { MatFormFieldModule } from '@angular/material/form-field';
import { MatInputModule } from '@angular/material/input';

import { MEAL_NOTE_MAX_LENGTH } from '../../../shared/meal-note';

export interface MealNoteDialogData {
  /** Nome da refeição, para o título. */
  mealLabel: string;
  /** Anotação atual, ou `null` quando ainda não há. */
  notes: string | null;
}

/** `notes` vazio remove a anotação. Cancelar fecha sem valor. */
export interface MealNoteDialogResult {
  notes: string;
}

/**
 * Escreve, troca ou remove a anotação de uma refeição do paciente: como ele
 * deve montar o prato, em texto livre. O paciente vê o texto como está,
 * inclusive as quebras de linha.
 */
@Component({
  selector: 'app-meal-note-dialog',
  imports: [
    ReactiveFormsModule,
    MatDialogTitle,
    MatDialogContent,
    MatDialogActions,
    MatButtonModule,
    MatFormFieldModule,
    MatInputModule,
  ],
  templateUrl: './meal-note-dialog.component.html',
  styleUrl: './meal-note-dialog.component.scss',
})
export class MealNoteDialogComponent {
  readonly #dialogRef = inject(MatDialogRef<MealNoteDialogComponent, MealNoteDialogResult>);
  readonly data = inject<MealNoteDialogData>(MAT_DIALOG_DATA);

  readonly maxLength = MEAL_NOTE_MAX_LENGTH;

  readonly notes = new FormControl(this.data.notes ?? '', {
    nonNullable: true,
    validators: [Validators.maxLength(MEAL_NOTE_MAX_LENGTH)],
  });
  readonly #notesValue = toSignal(this.notes.valueChanges, { initialValue: this.notes.value });

  readonly notesLength = computed(() => this.#notesValue().length);
  /** Salvar em branco sem anotação anterior não muda nada; o Remover cobre o apagar. */
  readonly canSave = computed(() => {
    const text = this.#notesValue().trim();
    return text.length > 0 && text.length <= this.maxLength;
  });

  save(): void {
    if (!this.canSave()) {
      this.notes.markAsTouched();
      return;
    }
    this.#dialogRef.close({ notes: this.notes.value.trim() });
  }

  remove(): void {
    this.#dialogRef.close({ notes: '' });
  }

  cancel(): void {
    this.#dialogRef.close();
  }
}
