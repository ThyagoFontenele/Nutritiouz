import { ChangeDetectionStrategy, Component, inject, OnInit, signal } from '@angular/core';
import { MatButtonModule } from '@angular/material/button';
import { MatCardModule } from '@angular/material/card';
import { MatDialog } from '@angular/material/dialog';
import { MatDividerModule } from '@angular/material/divider';
import { MatIconModule } from '@angular/material/icon';
import { MatListModule } from '@angular/material/list';
import { MatProgressSpinnerModule } from '@angular/material/progress-spinner';
import { Router, RouterLink } from '@angular/router';

import { AppContext } from '../../app-context';
import { User } from '../user';
import { Nutritionist } from '../../nutritionist/nutritionist';
import { NutritionistService } from '../../nutritionist/nutritionist.service';
import { ConfirmationDialogComponent } from '../../shared/confirmation-dialog/confirmation-dialog.component';
import { NutritiouzToolbarComponent } from '../../shared/nutritiouz-toolbar/nutritiouz-toolbar.component';
import { PersonalDataCardComponent } from '../../shared/personal-data-card/personal-data-card.component';
import { SnackbarService } from '../../shared/snackbar.service';
import { ThemeToggleComponent } from '../../shared/theme-toggle/theme-toggle.component';

@Component({
  selector: 'app-user-profile',
  templateUrl: './user-profile.component.html',
  styleUrl: './user-profile.component.scss',
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [
    MatButtonModule,
    MatCardModule,
    MatDividerModule,
    MatIconModule,
    MatListModule,
    MatProgressSpinnerModule,
    NutritiouzToolbarComponent,
    PersonalDataCardComponent,
    RouterLink,
    ThemeToggleComponent,
  ],
})
export class UserProfileComponent implements OnInit {
  readonly #router = inject(Router);
  readonly #app = inject(AppContext);
  readonly #nutritionistService = inject(NutritionistService);
  readonly #dialog = inject(MatDialog);
  readonly #snackbar = inject(SnackbarService);

  readonly nutritionist = signal<Nutritionist | null>(null);
  readonly loadingNutritionist = signal(true);
  readonly unlinking = signal(false);

  get user(): User {
    return this.#app.user!;
  }

  ngOnInit(): void {
    this.#loadNutritionist();
  }

  goToEdit(): void {
    this.#router.navigate(['/profile/edit']);
  }

  confirmUnlink(): void {
    const current = this.nutritionist();
    if (!current) return;

    const dialogRef = this.#dialog.open(ConfirmationDialogComponent, {
      data: {
        title: 'Desvincular nutricionista',
        message: `<p>Deseja encerrar o acompanhamento com <strong>${current.name}</strong>?</p>
          <p>Os alimentos prescritos por ele deixarão de aparecer no seu diário,
          o feedback que ele deixou sobre suas conversas com a IA será removido e
          o chat com ele ficará indisponível.
          Você poderá aceitar o convite de outro nutricionista depois.</p>`,
        confirmText: 'Desvincular',
        closeText: 'Cancelar',
      },
      width: '420px',
    });

    dialogRef.afterClosed().subscribe(confirmed => {
      if (!confirmed) return;

      this.unlinking.set(true);
      this.#nutritionistService.unlinkNutritionist().subscribe({
        next: () => {
          this.unlinking.set(false);
          this.nutritionist.set(null);
          this.#snackbar.open('Nutricionista desvinculado');
        },
        error: err => {
          this.unlinking.set(false);
          this.#snackbar.open(err?.error?.message ?? 'Erro ao desvincular nutricionista');
        },
      });
    });
  }

  #loadNutritionist(): void {
    this.loadingNutritionist.set(true);
    this.#nutritionistService.getMyNutritionist().subscribe({
      next: nutritionist => {
        this.nutritionist.set(nutritionist);
        this.loadingNutritionist.set(false);
      },
      error: () => {
        this.loadingNutritionist.set(false);
        this.#snackbar.open('Erro ao carregar seu nutricionista');
      },
    });
  }
}
