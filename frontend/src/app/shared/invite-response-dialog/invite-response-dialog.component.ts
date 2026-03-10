import { Component, inject } from '@angular/core';
import { MatButtonModule } from '@angular/material/button';
import {
  MAT_DIALOG_DATA,
  MatDialogActions,
  MatDialogContent,
  MatDialogRef,
  MatDialogTitle,
} from '@angular/material/dialog';
import { MatIconModule } from '@angular/material/icon';

import { PatientInviteResponse } from '../../nutritionist/nutritionist.service';

@Component({
  selector: 'app-invite-response-dialog',
  imports: [
    MatDialogTitle,
    MatDialogContent,
    MatDialogActions,
    MatButtonModule,
    MatIconModule,
  ],
  template: `
    <h2 mat-dialog-title>Convite de nutricionista</h2>
    <mat-dialog-content>
      <div class="invite-info">
        <mat-icon class="invite-icon">medical_services</mat-icon>
        <p class="mat-body-large">
          <strong>{{ data.nutritionistName }}</strong> convidou você para ser acompanhado(a) como paciente no Nutritiouz.
        </p>
        <p class="mat-body-medium">Deseja aceitar o convite?</p>
      </div>
    </mat-dialog-content>
    <mat-dialog-actions align="end">
      <button mat-button (click)="respond(false)">Recusar</button>
      <button mat-flat-button (click)="respond(true)">Aceitar</button>
    </mat-dialog-actions>
  `,
  styles: [`
    mat-dialog-content {
      padding: 20px 0;
    }
    .invite-info {
      display: flex;
      flex-direction: column;
      align-items: center;
      text-align: center;
      gap: 12px;
    }
    .invite-icon {
      font-size: 48px;
      width: 48px;
      height: 48px;
      color: #1976d2;
    }
  `],
})
export class InviteResponseDialogComponent {
  readonly data = inject<PatientInviteResponse>(MAT_DIALOG_DATA);
  readonly #dialogRef = inject(MatDialogRef<InviteResponseDialogComponent>);

  respond(accept: boolean): void {
    this.#dialogRef.close(accept);
  }
}
