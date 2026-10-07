import { DatePipe } from '@angular/common';
import { HttpErrorResponse, HttpStatusCode } from '@angular/common/http';
import { ChangeDetectionStrategy, Component, DestroyRef, signal, inject } from '@angular/core';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';
import { FormGroup, ReactiveFormsModule } from '@angular/forms';
import { MatButtonModule } from '@angular/material/button';
import { MatCardModule } from '@angular/material/card';
import { MatOption, provideNativeDateAdapter } from '@angular/material/core';
import { MatDatepickerModule } from '@angular/material/datepicker';
import { MatDividerModule } from '@angular/material/divider';
import { MatFormField, MatLabel } from '@angular/material/form-field';
import { MatIconModule } from '@angular/material/icon';
import { MatInputModule } from '@angular/material/input';
import { MatSnackBar } from '@angular/material/snack-bar';
import { MatSelectModule } from '@angular/material/select';
import { MatTooltipModule } from '@angular/material/tooltip';
import { Router } from '@angular/router';

import { AppContext } from '../../../app-context';
import { User } from '../../user';
import { UserService } from '../../user.service';
import { NutritiouzToolbarComponent } from '../../../shared/nutritiouz-toolbar/nutritiouz-toolbar.component';
import { UserFormService } from '../../../shared/user-form.service';
import { UserInfoFormControls, UserPasswordFormControls, UserPreferencesFormControls } from '../../../shared/user-forms.model';

@Component({
  selector: 'app-user-profile-edit',
  providers: [provideNativeDateAdapter()],
  templateUrl: './user-profile-edit.component.html',
  styleUrl: './user-profile-edit.component.scss',
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [
    DatePipe,
    ReactiveFormsModule,
    MatFormField,
    MatInputModule,
    MatLabel,
    MatIconModule,
    MatButtonModule,
    MatCardModule,
    MatDatepickerModule,
    MatDividerModule,
    MatOption,
    MatSelectModule,
    MatTooltipModule,
    NutritiouzToolbarComponent,
  ],
})
export class UserProfileEditComponent {
  readonly #destroyRef = inject(DestroyRef);
  readonly #router = inject(Router);
  readonly #snackbar = inject(MatSnackBar);
  readonly #userService = inject(UserService);
  readonly #userFormService = inject(UserFormService);
  readonly #app = inject(AppContext);

  hide = signal(true);

  /** loading até o histórico responder; locked quando a trava semanal está ativa. */
  readonly weightLock = signal<'loading' | 'unlocked' | 'locked'>('loading');
  readonly nextWeightChangeAt = signal<Date | null>(null);
  maxDate: Date;
  minDate: Date;

  userInfoForm: FormGroup<UserInfoFormControls>;
  userPreferencesForm: FormGroup<UserPreferencesFormControls>;
  userPasswordForm: FormGroup<UserPasswordFormControls>;

  get user(): User {
    return this.#app.user!;
  }

  constructor() {
    this.maxDate = new Date(this.#app.today.getFullYear() - 14, this.#app.today.getMonth(), this.#app.today.getDate());
    this.minDate = new Date(this.#app.today.getFullYear() - 100, 1, 1);

    this.userInfoForm = this.#userFormService.buildUserInfoForm(this.user);
    this.userPreferencesForm = this.#userFormService.buildUserPreferencesForm(this.user);
    this.userPasswordForm = this.#userFormService.buildUserPasswordForm();

    this.#userFormService.setupCaloriesCalculation(this.userInfoForm, this.userPreferencesForm, this.#destroyRef);
    this.#userFormService.setupPasswordValidation(this.userPasswordForm, this.#destroyRef);

    this.#loadWeightLock();
  }

  isFormValid(): boolean {
    const { password, confirmPassword } = this.userPasswordForm.getRawValue();
    const passwordValidation = password === '' || (password.length >= 6 && password === confirmPassword);
    return this.userInfoForm.valid && this.userPreferencesForm.valid && passwordValidation;
  }

  save(): void {
    if (!this.isFormValid()) {
      this.#snackbar.open('Formulário inválido');
      return;
    }

    const infoValues = this.userInfoForm.getRawValue();
    const preferencesValues = this.userPreferencesForm.getRawValue();

    const user: User = {
      id: this.user.id,
      name: infoValues.name ?? undefined,
      height: infoValues.height ?? undefined,
      weight: infoValues.weight ?? undefined,
      gender: infoValues.gender ?? undefined,
      birthDate: infoValues.birthDate ?? undefined,
      activityLevel: preferencesValues.activityLevel ?? undefined,
      goal: preferencesValues.goal ?? undefined,
      caloriesBurned: preferencesValues.caloriesBurned ?? undefined,
      dietType: preferencesValues.dietType ?? undefined,
      allergies: preferencesValues.allergies ?? undefined,
      email: this.user.email,
      password: this.userPasswordForm.value.password || undefined,
    };

    this.#userService.update(user).subscribe({
      next: (updatedUser) => {
        this.#app.setUser(updatedUser);
        this.#snackbar.open('Perfil atualizado com sucesso');
        this.#router.navigate(['/profile']);
      },
      error: (error: HttpErrorResponse) => {
        this.#snackbar.open(error.status === HttpStatusCode.Conflict
          ? 'O peso só pode ser alterado uma vez por semana'
          : 'Erro ao atualizar perfil');
      },
    });
  }

  // O campo começa desabilitado para o paciente não digitar um peso que a trava
  // descartaria. O save continua mandando o peso atual (getRawValue) e o cálculo
  // de calorias lê o valor do controle, então os dois seguem iguais travados.
  #loadWeightLock(): void {
    const weight = this.userInfoForm.controls.weight;
    weight.disable({ emitEvent: false });

    this.#userService.getWeightHistory()
      .pipe(takeUntilDestroyed(this.#destroyRef))
      .subscribe({
        next: ({ nextChangeAt }) => {
          if (nextChangeAt) {
            this.nextWeightChangeAt.set(new Date(nextChangeAt));
            this.weightLock.set('locked');
            return;
          }
          weight.enable({ emitEvent: false });
          this.weightLock.set('unlocked');
        },
        // Sem o status, libera o campo: o backend continua barrando com 409.
        error: () => {
          weight.enable({ emitEvent: false });
          this.weightLock.set('unlocked');
        },
      });
  }

  toggleHide(event: MouseEvent) {
    this.hide.set(!this.hide());
    event.stopPropagation();
  }

  goBack(): void {
    this.#router.navigate(['/profile']);
  }
}
