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
  templateUrl: './invite-response-dialog.component.html',
  styleUrl: './invite-response-dialog.component.scss',
})
export class InviteResponseDialogComponent {
  readonly data = inject<PatientInviteResponse>(MAT_DIALOG_DATA);
  readonly #dialogRef = inject(MatDialogRef<InviteResponseDialogComponent>);

  respond(accept: boolean): void {
    this.#dialogRef.close(accept);
  }
}
