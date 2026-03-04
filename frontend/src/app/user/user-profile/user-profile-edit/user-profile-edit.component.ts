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
import { User } from '../../user';
import { UserService } from '../../user.service';
import { NutritiouzToolbarComponent } from '../../../shared/nutritiouz-toolbar/nutritiouz-toolbar.component';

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
      caloriesTarget: new FormControl(this.user.caloriesTarget || null, [Validators.required]),
      dietType: new FormControl(this.user.dietType || null, [Validators.required]),
      allergies: new FormControl(this.user.allergies || ''),
      preferences: new FormControl(this.user.preferences || ''),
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
  }

  isFormValid(): boolean {
    const password = this.userPasswordForm.value.password;
    const confirm = this.userPasswordForm.value.confirmPassword;
    const passwordValidation = password === '' || (password.length >= 6 && password === confirm);
    return this.userInfoForm.valid && this.userPreferencesForm.valid && passwordValidation;
  }

  saveProfile(): void {
    if (!this.isFormValid()) {
      this.#snackbar.open('Formulário inválido');
      return;
    }

    const user: User = {
      id: this.user.id,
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
}
