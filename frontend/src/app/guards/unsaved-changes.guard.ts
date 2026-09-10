import { inject } from '@angular/core';
import { MatDialog } from '@angular/material/dialog';
import { CanDeactivateFn } from '@angular/router';
import { map } from 'rxjs/operators';

import { ConfirmationDialogComponent, ConfirmationDialogData } from '../shared/confirmation-dialog/confirmation-dialog.component';

/**
 * Contrato das telas protegidas pelo `unsavedChangesGuard`: a tela só responde
 * se há rascunho não salvo. A confirmação fica no guard para que o aviso seja o
 * mesmo em toda a aplicação.
 */
export interface UnsavedChangesAware {
  hasUnsavedChanges(): boolean;
}

/**
 * Impede a saída da rota enquanto houver alterações não salvas. Cobre o botão
 * de voltar da toolbar, links e o voltar do navegador — recarregar ou fechar a
 * aba não passa pelo router e precisa do `beforeunload` no próprio componente.
 */
export const unsavedChangesGuard: CanDeactivateFn<UnsavedChangesAware> = component => {
  if (!component.hasUnsavedChanges()) {
    return true;
  }

  const dialog = inject(MatDialog);

  const dialogRef = dialog.open<ConfirmationDialogComponent, ConfirmationDialogData, boolean>(
    ConfirmationDialogComponent, {
      data: {
        title: 'Sair sem salvar?',
        message: `<p>Existem alterações que ainda não foram salvas.</p>
          <p>Se sair agora, elas serão perdidas.</p>`,
        confirmText: 'Sair sem salvar',
        closeText: 'Continuar editando',
      },
      width: '420px',
    });

  return dialogRef.afterClosed().pipe(map(confirmed => confirmed === true));
};
