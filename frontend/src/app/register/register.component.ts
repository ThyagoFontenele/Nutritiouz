import { HttpErrorResponse } from '@angular/common/http';
import { ChangeDetectionStrategy, Component, DestroyRef, signal, inject } from '@angular/core';
import { FormBuilder, FormControl, FormGroup, ReactiveFormsModule, Validators } from '@angular/forms';
import { MatButtonModule } from '@angular/material/button';
import { MatOption, provideNativeDateAdapter } from '@angular/material/core';
import { MatDatepickerModule } from '@angular/material/datepicker';
import { MatFormField, MatLabel } from '@angular/material/form-field';
import { MatIconModule } from '@angular/material/icon';
import { MatInputModule } from '@angular/material/input';
import { MatSnackBar } from '@angular/material/snack-bar';
import { MatStepperModule } from '@angular/material/stepper';
import { MatSelectModule } from '@angular/material/select';
import { ActivatedRoute, Router } from '@angular/router';
import { Observable } from 'rxjs';

import { AppContext } from '../app-context';
import { NutritionistService } from '../nutritionist/nutritionist.service';
import { User } from '../user/user';
import { UserService } from '../user/user.service';
import { UserLoginForm } from './user-login-form.model';
import { NutritiouzToolbarComponent } from '../shared/nutritiouz-toolbar/nutritiouz-toolbar.component';
import { UserFormService } from '../shared/user-form.service';
import { UserInfoFormControls, UserPreferencesFormControls } from '../shared/user-forms.model';

@Component({
  selector: 'app-register',
  providers: [provideNativeDateAdapter()],
  templateUrl: './register.component.html',
  styleUrl: './register.component.scss',
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [
    ReactiveFormsModule,
    MatFormField,
    MatInputModule,
    MatLabel,
    MatIconModule,
    MatButtonModule,
    MatDatepickerModule,
    MatStepperModule,
    MatOption,
    MatSelectModule,
    NutritiouzToolbarComponent,
  ],
})
export class RegisterComponent {

  readonly #destroyRef = inject(DestroyRef);
  readonly #formBuilder = inject(FormBuilder);
  readonly #route = inject(ActivatedRoute);
  readonly #router = inject(Router);
  readonly #snackbar = inject(MatSnackBar);
  readonly #userService = inject(UserService);
  readonly #nutritionistService = inject(NutritionistService);
  readonly #app = inject(AppContext);
  readonly #userFormService = inject(UserFormService);

  /**
   * `true` quando a tela é aberta pelo nutricionista em
   * `/nutritionist/patients/new`. O formulário é o mesmo do auto-cadastro; o
   * que muda é o endpoint — que já cria o vínculo, sem convite a aceitar — e
   * para onde se volta no fim.
   */
  readonly registeringPatient = this.#route.snapshot.data['patientOfNutritionist'] === true;

  hide = signal(true);
  maxDate: Date;
  minDate: Date;

  userInfoForm: FormGroup<UserInfoFormControls>;
  userPreferencesForm: FormGroup<UserPreferencesFormControls>;
  userLoginForm: FormGroup<UserLoginForm>;

  constructor() {

    this.maxDate = new Date(this.#app.today.getFullYear() - 14, this.#app.today.getMonth(), this.#app.today.getDate());
    this.minDate = new Date(this.#app.today.getFullYear() - 100, 1, 1);

    this.userInfoForm = this.#userFormService.buildUserInfoForm();
    this.userPreferencesForm = this.#userFormService.buildUserPreferencesForm();
    this.userPreferencesForm.controls.caloriesBurned.disable();

    this.#userFormService.setupCaloriesCalculation(this.userInfoForm, this.userPreferencesForm, this.#destroyRef);

    this.userLoginForm = this.#formBuilder.group<UserLoginForm>({
      email: new FormControl('', { nonNullable: true, validators: [Validators.required, Validators.email] }),
      password: new FormControl('', {
        nonNullable: true,
        validators: [Validators.required, Validators.minLength(6)],
      }),
      confirmPassword: new FormControl('', {
        nonNullable: true,
        validators: [Validators.required, Validators.minLength(6)],
      }),
    });

    this.userLoginForm.controls.password.valueChanges.subscribe(value => {
      if (value !== this.userLoginForm.value.confirmPassword) {
        this.userLoginForm.controls.confirmPassword.setErrors({ notEqual: true });
        return;
      }
      this.userLoginForm.controls.confirmPassword.setErrors(null);
    });

    this.userLoginForm.controls.confirmPassword.valueChanges.subscribe(value => {
      if (value !== this.userLoginForm.value.password) {
        this.userLoginForm.controls.confirmPassword.setErrors({ notEqual: true });
        return;
      }
      this.userLoginForm.controls.confirmPassword.setErrors(null);
    });
  }

  register(): void {
    const preferencesValues = this.userPreferencesForm.getRawValue();

    const user: User = {
      name: this.userInfoForm.value.name ?? undefined,
      height: this.userInfoForm.value.height ?? undefined,
      weight: this.userInfoForm.value.weight ?? undefined,
      gender: this.userInfoForm.value.gender ?? undefined,
      birthDate: this.userInfoForm.value.birthDate ?? undefined,
      activityLevel: preferencesValues.activityLevel ?? undefined,
      goal: preferencesValues.goal ?? undefined,
      caloriesBurned: preferencesValues.caloriesBurned ?? undefined,
      dietType: preferencesValues.dietType ?? undefined,
      allergies: preferencesValues.allergies ?? undefined,
      email: this.userLoginForm.value.email,
      password: this.userLoginForm.value.password,
    };

    const request$: Observable<unknown> = this.registeringPatient
      ? this.#nutritionistService.createPatient(user)
      : this.#userService.register(user);

    request$.subscribe({
      next: () => {
        if (this.registeringPatient) {
          this.#snackbar.open(`${user.name} já está na sua lista de pacientes`);
          this.#router.navigate(['/nutritionist/patients']);
          return;
        }

        this.#snackbar.open('Registrado com sucesso');
        this.#router.navigate(['../']);
      },
      error: (error: HttpErrorResponse) => {
        this.#snackbar.open(this.#registerErrorMessage(error));
      },
    });
  }

  toggleHide(event: MouseEvent) {
    this.hide.set(!this.hide());
    event.stopPropagation();
  }

  /**
   * A API responde em inglês. Só a colisão de e-mail é acionável por quem está
   * preenchendo o formulário — o resto vira mensagem genérica.
   */
  #registerErrorMessage(error: HttpErrorResponse): string {
    if (error.error?.message === 'this email already registered') {
      return 'Este e-mail já está cadastrado';
    }

    return 'Algo deu errado';
  }
}
