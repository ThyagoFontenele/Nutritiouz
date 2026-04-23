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

import { AppContext } from '../app-context';
import { User, UserGoal } from '../user/user';
import { UserService } from '../user/user.service';
import { UserLoginForm } from './user-login-form.model';
import { NutritiouzToolbarComponent } from '../shared/nutritiouz-toolbar/nutritiouz-toolbar.component';
import { UserDataCalculatorService } from '../shared/calorie-calculator.service';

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

  readonly #formBuilder = inject(FormBuilder);
  readonly #router = inject(Router);
  readonly #snackbar = inject(MatSnackBar);
  readonly #userService = inject(UserService);
  readonly #app = inject(AppContext);
  readonly #userDataCalculator = inject(UserDataCalculatorService);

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
      caloriesBurned: new FormControl(null),
      caloriesTarget: new FormControl(null),
      dietType: new FormControl(null, [Validators.required]),
      allergies: new FormControl(''),
    });

    // Desabilitar o campo de calorias (será calculado automaticamente)
    this.userPreferencesForm.controls['caloriesBurned'].disable();

    // Atualizar calorias quando os campos relevantes mudarem
    this.userInfoForm.valueChanges.subscribe(() => this.updateCalories());
    this.userPreferencesForm.controls['activityLevel'].valueChanges.subscribe(() => this.updateCalories());
    this.userPreferencesForm.controls['goal'].valueChanges.subscribe(() => this.updateCalories());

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

  private updateCalories(): void {
    const height = this.userInfoForm.controls['height'].value;
    const weight = this.userInfoForm.controls['weight'].value;
    const birthDate = this.userInfoForm.controls['birthDate'].value;
    const gender = this.userInfoForm.controls['gender'].value;
    const activityLevel = this.userPreferencesForm.controls['activityLevel'].value;
    const goal = this.userPreferencesForm.controls['goal'].value as UserGoal;

    // Validar se todos os campos necessários estão preenchidos
    if (!height || !weight || !birthDate || !gender || !activityLevel || !goal) {
      return;
    }

    const age = this.#userDataCalculator.calculateAge(new Date(birthDate));

    const calories = this.#userDataCalculator.calculateDailyCalories({
      weight: parseFloat(weight),
      height: parseFloat(height),
      age: age,
      gender: parseInt(gender),
      activityLevel: parseInt(activityLevel),
    });
    
    this.userPreferencesForm.controls['caloriesBurned'].setValue(calories, { emitEvent: false });
    
    let caloriesTarget = calories;
    if (goal == UserGoal.LoseWeight) {
      caloriesTarget -= 500;
    } else if (goal == UserGoal.GainWeight) {
      caloriesTarget += 500;
    }
    
    this.userPreferencesForm.controls['caloriesTarget'].setValue(caloriesTarget, { emitEvent: false });
  }

  register(): void {
    const preferencesValues = this.userPreferencesForm.getRawValue(); // getRawValue inclui campos desabilitados
    
    const user: User = {
      name: this.userInfoForm.value.name,
      height: parseFloat(this.userInfoForm.value.height),
      weight: parseFloat(this.userInfoForm.value.weight),
      gender: parseInt(this.userInfoForm.value.gender),
      birthDate: this.userInfoForm.value.birthDate,
      activityLevel: parseInt(preferencesValues.activityLevel),
      goal: parseInt(preferencesValues.goal),
      caloriesTarget: parseInt(preferencesValues.caloriesTarget),
      caloriesBurned: parseInt(preferencesValues.caloriesBurned),
      dietType: parseInt(preferencesValues.dietType),
      allergies: preferencesValues.allergies,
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
