import { inject, Injectable } from '@angular/core';
import { MatDialog } from '@angular/material/dialog';
import { catchError, concatMap, EMPTY, from } from 'rxjs';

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
    // Um usuário só pode ter um nutricionista: ao aceitar um convite o backend
    // recusa os demais, então a fila para no primeiro aceite.
    let accepted = false;

    from(invites).pipe(
      // A guarda mora aqui, e não num takeWhile: `from` emite o array inteiro
      // de forma síncrona, então o predicado rodaria antes do primeiro
      // diálogo abrir. O projeto do concatMap é lazy, um convite por vez.
      concatMap(invite => {
        if (accepted) return EMPTY;

        const dialogRef = this.#dialog.open(InviteResponseDialogComponent, {
          data: invite,
          width: '420px',
          disableClose: true,
        });

        return dialogRef.afterClosed().pipe(
          concatMap((answer: boolean | undefined) => {
            if (answer === undefined) return EMPTY;

            return this.#nutritionistService.respondInvite(invite.id, answer).pipe(
              concatMap(() => {
                accepted = answer;

                const msg = answer
                  ? `Você agora é paciente de ${invite.nutritionistName}`
                  : `Convite de ${invite.nutritionistName} recusado`;
                this.#snackbar.open(msg);
                return EMPTY;
              }),
              // Erro aqui não pode derrubar a fila: sem o catchError, um
              // convite que falha cancela os convites restantes da sessão.
              catchError(err => {
                const fallback = answer ? 'Erro ao aceitar convite' : 'Erro ao recusar convite';
                this.#snackbar.open(err?.error?.message ?? fallback);
                return EMPTY;
              }),
            );
          }),
        );
      }),
    ).subscribe();
  }
}
