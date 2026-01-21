import { ChangeDetectionStrategy, Component, signal, inject } from '@angular/core';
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

import { AppContext } from '../shared/app-context';
import { NutritiouzToolbarComponent } from '../shared/nutritiouz-toolbar/nutritiouz-toolbar.component';
import { User } from '../shared/user/user';
import { UserService } from '../shared/user/user.service';
import { UserLoginForm } from './user-login-form.model';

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
    NutritiouzToolbarComponent
  ],
})
export class RegisterComponent {

  readonly #formBuilder = inject(FormBuilder);
  readonly #router = inject(Router);
  readonly #snackbar = inject(MatSnackBar);
  readonly #userService = inject(UserService);
  readonly #app = inject(AppContext);

  hide = signal(true);
  maxDate: Date;
  minDate: Date;

  userInfoForm: FormGroup;
  userPreferencesForm: FormGroup;
  userLoginForm: FormGroup<UserLoginForm>;

  constructor() {

    this.maxDate = new Date(this.#app.today.getFullYear() - 14, this.#app.today.getMonth(), this.#app.today.getDate());
    this.minDate = new Date(this.#app.today.getFullYear() - 100, 1, 1);

    this.userInfoForm = this.#formBuilder.group({
      name: new FormControl('', [Validators.required]),
      height: new FormControl(null, [Validators.required]),
      weight: new FormControl(null, [Validators.required]),
      gender: new FormControl(null, [Validators.required]),
      birthDate: new FormControl(null, [Validators.required]),
    });

    this.userPreferencesForm = this.#formBuilder.group({
      activityLevel: new FormControl(null, [Validators.required]),
      goal: new FormControl(null, [Validators.required]),
      caloriesTarget: new FormControl(null, [Validators.required]),
      dietType: new FormControl(null, [Validators.required]),
      allergies: new FormControl(''),
      preferences: new FormControl(''),
    });

    this.userLoginForm = this.#formBuilder.group<UserLoginForm>({
      email: new FormControl('', { nonNullable: true, validators: [Validators.required, Validators.email] }),
      password: new FormControl('', {
        nonNullable: true,
        validators: [
          Validators.required,
          Validators.minLength(6),
          //Validators.pattern(/(?=.*\d)(?=.*[a-z])(?=.*[A-Z]).{8,}/),
        ],
      }),
      confirmPassword: new FormControl('', {
        nonNullable: true,
        validators: [
          Validators.required,
          Validators.minLength(6),
          //Validators.pattern(/(?=.*\d)(?=.*[a-z])(?=.*[A-Z]).{6,}/),
        ],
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
    const user: User = {
      name: this.userInfoForm.value.name,
      height: parseFloat(this.userInfoForm.value.height),
      weight: parseFloat(this.userInfoForm.value.weight),
      gender: parseInt(this.userInfoForm.value.gender),
      birthDate: this.userInfoForm.value.birthDate,
      activityLevel: parseInt(this.userPreferencesForm.value.activityLevel),
      goal: parseInt(this.userPreferencesForm.value.goal),
      caloriesTarget: parseInt(this.userPreferencesForm.value.caloriesTarget),
      dietType: parseInt(this.userPreferencesForm.value.dietType),
      allergies: this.userPreferencesForm.value.allergies,
      preferences: this.userPreferencesForm.value.preferences,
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
