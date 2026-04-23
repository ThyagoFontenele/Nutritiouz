import { ChangeDetectionStrategy, Component, signal, inject } from '@angular/core';
import { FormBuilder, FormControl, FormGroup, ReactiveFormsModule, Validators } from '@angular/forms';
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
import { Router } from '@angular/router';

import { AppContext } from '../../../app-context';
import { User, UserGoal } from '../../user';
import { UserService } from '../../user.service';
import { NutritiouzToolbarComponent } from '../../../shared/nutritiouz-toolbar/nutritiouz-toolbar.component';
import { UserDataCalculatorService } from '../../../shared/calorie-calculator.service';

@Component({
  selector: 'app-user-profile-edit',
  providers: [provideNativeDateAdapter()],
  templateUrl: './user-profile-edit.component.html',
  styleUrl: './user-profile-edit.component.scss',
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [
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
    NutritiouzToolbarComponent,
  ],
})
export class UserProfileEditComponent {
  readonly #formBuilder = inject(FormBuilder);
  readonly #router = inject(Router);
  readonly #snackbar = inject(MatSnackBar);
  readonly #userService = inject(UserService);
  readonly #calorieCalculator = inject(UserDataCalculatorService);
  readonly #app = inject(AppContext);

  hide = signal(true);
  maxDate: Date;
  minDate: Date;

  userInfoForm: FormGroup;
  userPreferencesForm: FormGroup;
  userPasswordForm: FormGroup;

  get user(): User {
    return this.#app.user!;
  }
  
  constructor() {
    this.maxDate = new Date(this.#app.today.getFullYear() - 14, this.#app.today.getMonth(), this.#app.today.getDate());
    this.minDate = new Date(this.#app.today.getFullYear() - 100, 1, 1);

    this.userInfoForm = this.#formBuilder.group({
      name: new FormControl(this.user.name || '', [Validators.required]),
      height: new FormControl(this.user.height || null, [Validators.required]),
      weight: new FormControl(this.user.weight || null, [Validators.required]),
      gender: new FormControl(this.user.gender || null, [Validators.required]),
      birthDate: new FormControl(this.user.birthDate || null, [Validators.required]),
    });

    this.userPreferencesForm = this.#formBuilder.group({
      activityLevel: new FormControl(this.user.activityLevel || null, [Validators.required]),
      goal: new FormControl(this.user.goal || null, [Validators.required]),
      caloriesTarget: new FormControl(this.user.caloriesTarget || null),
      caloriesBurned: new FormControl(this.user.caloriesBurned || null),
      dietType: new FormControl(this.user.dietType || null, [Validators.required]),
      allergies: new FormControl(this.user.allergies || ''),
    });

    this.userPasswordForm = this.#formBuilder.group({
      password: new FormControl('', { nonNullable: true }),
      confirmPassword: new FormControl('', { nonNullable: true }),
    });

    this.userPasswordForm.controls['password'].valueChanges.subscribe(value => {
      const confirm = this.userPasswordForm.value.confirmPassword;
      if (value && confirm && value !== confirm) {
        this.userPasswordForm.controls['confirmPassword'].setErrors({ notEqual: true });
      } else if (value === '' && confirm === '') {
        this.userPasswordForm.controls['confirmPassword'].setErrors(null);
      } else if (value && confirm && value === confirm) {
        this.userPasswordForm.controls['confirmPassword'].setErrors(null);
      }
    });

    this.userPasswordForm.controls['confirmPassword'].valueChanges.subscribe(value => {
      const password = this.userPasswordForm.value.password;
      if (value && password && value !== password) {
        this.userPasswordForm.controls['confirmPassword'].setErrors({ notEqual: true });
      } else if (value === '' && password === '') {
        this.userPasswordForm.controls['confirmPassword'].setErrors(null);
      } else if (value && password && value === password) {
        this.userPasswordForm.controls['confirmPassword'].setErrors(null);
      }
    });

    this.userInfoForm.controls['weight'].valueChanges.subscribe(() => this.updateCalories());
    this.userPreferencesForm.controls['activityLevel'].valueChanges.subscribe(() => this.updateCalories());
    this.userPreferencesForm.controls['goal'].valueChanges.subscribe(() => this.updateCalories());
  }

  isFormValid(): boolean {
    const password = this.userPasswordForm.value.password;
    const confirm = this.userPasswordForm.value.confirmPassword;
    const passwordValidation = password === '' || (password.length >= 6 && password === confirm);
    return this.userInfoForm.valid && this.userPreferencesForm.valid && passwordValidation;
  }

  save(): void {
    if (!this.isFormValid()) {
      this.#snackbar.open('Formulário inválido');
      return;
    }

    const preferencesValues = this.userPreferencesForm.getRawValue(); // getRawValue inclui campos desabilitados

    const user: User = {
      id: this.user.id,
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
      email: this.user.email,
      password: this.userPasswordForm.value.password || undefined,
    };

    this.#userService.update(user).subscribe({
      next: (updatedUser) => {
        this.#app.setUser(updatedUser);
        this.#snackbar.open('Perfil atualizado com sucesso');
        this.#router.navigate(['/profile']);
      },
      error: () => {
        this.#snackbar.open('Erro ao atualizar perfil');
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

    const age = this.#calorieCalculator.calculateAge(new Date(birthDate));

    const calories = this.#calorieCalculator.calculateDailyCalories({
      weight: parseFloat(weight),
      height: parseFloat(height),
      age: age,
      gender: parseInt(gender),
      activityLevel: parseInt(activityLevel),
    });

    let caloriesTarget = calories;
    if (goal == UserGoal.LoseWeight) {
      caloriesTarget -= 500;
    } else if (goal == UserGoal.GainWeight) {
      caloriesTarget += 500;
    }

    this.userPreferencesForm.controls['caloriesBurned'].setValue(calories, { emitEvent: false });
    this.userPreferencesForm.controls['caloriesTarget'].setValue(caloriesTarget, { emitEvent: false });
  }
}
