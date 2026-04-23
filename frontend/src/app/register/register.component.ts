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
import { Router } from '@angular/router';

import { AppContext } from '../app-context';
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
  readonly #router = inject(Router);
  readonly #snackbar = inject(MatSnackBar);
  readonly #userService = inject(UserService);
  readonly #app = inject(AppContext);
  readonly #userFormService = inject(UserFormService);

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
      caloriesTarget: preferencesValues.caloriesTarget ?? 0,
      caloriesBurned: preferencesValues.caloriesBurned ?? undefined,
      dietType: preferencesValues.dietType ?? undefined,
      allergies: preferencesValues.allergies ?? undefined,
      email: this.userLoginForm.value.email,
      password: this.userLoginForm.value.password,
    };

    this.#userService
      .register(user)
      .subscribe({
        next: () => {
          this.#snackbar.open('Registrado com sucesso');
          this.#router.navigate(['../']);
        },
        error: () => {
          this.#snackbar.open('Algo deu errado');
        },
      });
  }

  toggleHide(event: MouseEvent) {
    this.hide.set(!this.hide());
    event.stopPropagation();
  }
}
