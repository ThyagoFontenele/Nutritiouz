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

@Component({
  selector: 'app-invite-dialog',
  imports: [
    FormsModule,
    MatDialogTitle,
    MatDialogContent,
    MatDialogActions,
    MatButtonModule,
    MatFormFieldModule,
    MatInputModule,
  ],
  template: `
    <h2 mat-dialog-title>Convidar paciente</h2>
    <mat-dialog-content>
      <p class="mat-body-medium">
        Informe o email do paciente cadastrado no Nutritiouz para enviar um convite.
      </p>
      <mat-form-field class="w-full" appearance="outline">
        <mat-label>Email do paciente</mat-label>
        <input matInput [(ngModel)]="email" type="email" placeholder="paciente@email.com">
      </mat-form-field>
    </mat-dialog-content>
    <mat-dialog-actions align="end">
      <button mat-button (click)="close()">Cancelar</button>
      <button mat-flat-button [disabled]="!email" (click)="confirm()">Enviar convite</button>
    </mat-dialog-actions>
  `,
  styles: [`
    mat-dialog-content {
      padding: 20px 0;
    }
    mat-form-field {
      margin-top: 12px;
    }
  `],
})
export class InviteDialogComponent {
  readonly #dialogRef = inject(MatDialogRef<InviteDialogComponent>);

  email = '';

  confirm(): void {
    if (this.email) {
      this.#dialogRef.close(this.email);
    }
  }

  close(): void {
    this.#dialogRef.close(null);
  }
}
