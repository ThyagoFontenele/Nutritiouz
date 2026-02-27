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
  template: `
    <h2 mat-dialog-title>Substituir alimento</h2>
    <mat-dialog-content>
      <p class="mat-body-medium">
        A IA irá sugerir <strong>3 alimentos</strong> equivalentes para substituir
        "<strong>{{ data.foodName }}</strong>" com base no seu perfil nutricional.
      </p>
      <mat-form-field class="w-full" appearance="outline">
        <mat-label>Motivo da substituição (opcional)</mat-label>
        <textarea matInput
          [(ngModel)]="reason"
          placeholder="Ex: Não quero mais comer arroz"
          rows="3">
        </textarea>
        <mat-hint>Ajuda a IA a sugerir opções mais adequadas</mat-hint>
      </mat-form-field>
    </mat-dialog-content>
    <mat-dialog-actions align="end">
      <button mat-button (click)="close()">Cancelar</button>
      <button mat-flat-button color="primary" (click)="confirm()">Substituir</button>
    </mat-dialog-actions>
  `,
  styles: [`
    mat-dialog-content {
      padding: 20px 0;
    }
    mat-form-field {
      margin-top: 16px;
    }
  `]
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
