import { inject, Injectable } from '@angular/core';
import { MatDialog } from '@angular/material/dialog';
import { concatMap, EMPTY, from } from 'rxjs';

import { NutritionistService, PatientInviteResponse } from '../nutritionist/nutritionist.service';
import { InviteResponseDialogComponent } from './invite-response-dialog/invite-response-dialog.component';
import { SnackbarService } from './snackbar.service';

@Injectable({
  providedIn: 'root',
})
export class InviteNotificationService {
  readonly #nutritionistService = inject(NutritionistService);
  readonly #dialog = inject(MatDialog);
  readonly #snackbar = inject(SnackbarService);

  checkPendingInvites(): void {
    this.#nutritionistService.getPendingInvites().subscribe({
      next: invites => {
        if (!invites || invites.length === 0) return;
        this.#processInvitesSequentially(invites);
      },
      error: () => {
        // Silently fail — invite check is non-critical
      },
    });
  }

  #processInvitesSequentially(invites: PatientInviteResponse[]): void {
    from(invites).pipe(
      concatMap(invite => {
        const dialogRef = this.#dialog.open(InviteResponseDialogComponent, {
          data: invite,
          width: '420px',
          disableClose: true,
        });

        return dialogRef.afterClosed().pipe(
          concatMap((accepted: boolean | undefined) => {
            if (accepted === undefined) return EMPTY;

            return this.#nutritionistService.respondInvite(invite.id, accepted).pipe(
              concatMap(() => {
                const msg = accepted
                  ? `Você agora é paciente de ${invite.nutritionistName}`
                  : `Convite de ${invite.nutritionistName} recusado`;
                this.#snackbar.open(msg);
                return EMPTY;
              }),
            );
          }),
        );
      }),
    ).subscribe();
  }
}
