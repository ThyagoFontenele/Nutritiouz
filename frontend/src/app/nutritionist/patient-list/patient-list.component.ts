import { Component, OnInit, inject, signal } from '@angular/core';
import { MatButtonModule } from '@angular/material/button';
import { MatCardModule } from '@angular/material/card';
import { MatDialog } from '@angular/material/dialog';
import { MatIconModule } from '@angular/material/icon';
import { MatListModule } from '@angular/material/list';
import { MatMenuModule } from '@angular/material/menu';
import { MatProgressSpinnerModule } from '@angular/material/progress-spinner';
import { Router } from '@angular/router';

import { AppContext } from '../../app-context';
import { LoginService } from '../../login/login.service';
import { NutritionistService } from '../nutritionist.service';
import { NutritiouzToolbarComponent } from '../../shared/nutritiouz-toolbar/nutritiouz-toolbar.component';
import { ThemeToggleComponent } from '../../shared/theme-toggle/theme-toggle.component';
import { SnackbarService } from '../../shared/snackbar.service';
import { User } from '../../user/user';
import { InviteDialogComponent } from '../invite-dialog/invite-dialog.component';
import { ConfirmationDialogComponent } from '../../shared/confirmation-dialog/confirmation-dialog.component';

@Component({
  selector: 'app-patient-list',
  imports: [
    MatButtonModule,
    MatCardModule,
    MatIconModule,
    MatListModule,
    MatMenuModule,
    MatProgressSpinnerModule,
    NutritiouzToolbarComponent,
    ThemeToggleComponent,
  ],
  templateUrl: './patient-list.component.html',
  styleUrl: './patient-list.component.scss',
})
export class PatientListComponent implements OnInit {
  readonly #nutritionistService = inject(NutritionistService);
  readonly #snackbar = inject(SnackbarService);
  readonly #dialog = inject(MatDialog);
  readonly #loginService = inject(LoginService);
  readonly #router = inject(Router);
  readonly #app = inject(AppContext);

  patients = signal<User[]>([]);
  loading = signal(true);

  ngOnInit(): void {
    this.loadPatients();
  }

  loadPatients(): void {
    this.loading.set(true);
    this.#nutritionistService.listPatients().subscribe({
      next: patients => {
        this.patients.set(patients ?? []);
        this.loading.set(false);
      },
      error: () => {
        this.#snackbar.open('Erro ao carregar pacientes. Tente novamente.');
        this.loading.set(false);
      },
    });
  }

  openInviteDialog(): void {
    const dialogRef = this.#dialog.open(InviteDialogComponent, { width: '420px' });

    dialogRef.afterClosed().subscribe((email: string | null) => {
      if (!email) return;

      this.#nutritionistService.sendInvite(email).subscribe({
        next: () => {
          this.#snackbar.open(`Convite enviado para ${email}`);
        },
        error: (err) => {
          const msg = err?.error?.message ?? 'Erro ao enviar convite';
          this.#snackbar.open(msg);
        },
      });
    });
  }

  /**
   * Abre a tela de registro no modo "paciente do nutricionista": a conta nasce
   * já vinculada, sem convite para o paciente aceitar.
   */
  goToPatientRegister(): void {
    this.#router.navigate(['/nutritionist/patients/new']);
  }

  goToPatient(patient: User): void {
    this.#router.navigate(['/nutritionist/patients', patient.id]);
  }

  confirmRemovePatient(patient: User, event: Event): void {
    // A linha inteira navega para o paciente; o menu não pode disparar isso.
    event.stopPropagation();

    const dialogRef = this.#dialog.open(ConfirmationDialogComponent, {
      data: {
        title: 'Remover paciente',
        message: `<p>Encerrar o acompanhamento de <strong>${patient.name}</strong>?</p>
          <p>Os alimentos que você prescreveu serão removidos e o paciente
          ficará livre para ser acompanhado por outro nutricionista.
          O histórico de consultas é preservado.</p>`,
        confirmText: 'Remover',
        closeText: 'Cancelar',
      },
      width: '420px',
    });

    dialogRef.afterClosed().subscribe(confirmed => {
      if (!confirmed || patient.id == null) return;

      this.#nutritionistService.removePatient(patient.id).subscribe({
        next: () => {
          this.#snackbar.open(`${patient.name} não é mais seu paciente`);
          this.loadPatients();
        },
        error: err => {
          this.#snackbar.open(err?.error?.message ?? 'Erro ao remover paciente');
        },
      });
    });
  }

  confirmLogout(): void {
    const dialogRef = this.#dialog.open(ConfirmationDialogComponent, {
      data: {
        title: 'Sair',
        message: '<p>Tem certeza que deseja sair do aplicativo?</p>',
        confirmText: 'Sair',
        closeText: 'Cancelar',
      },
      width: '400px',
    });

    dialogRef.afterClosed().subscribe(confirmed => {
      if (!confirmed) return;

      this.#loginService.logout().subscribe(() => {
        this.#app.clearSession();
        setTimeout(() => this.#router.navigate(['/auth/login']), 200);
      });
    });
  }
}
