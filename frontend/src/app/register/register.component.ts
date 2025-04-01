import { CommonModule } from '@angular/common';
import { ChangeDetectionStrategy, Component, signal } from '@angular/core';
import { FormBuilder, FormControl, FormGroup, ReactiveFormsModule, Validators } from '@angular/forms';
import { MatButtonModule } from '@angular/material/button';
import { provideNativeDateAdapter } from '@angular/material/core';
import { MatDatepickerModule } from '@angular/material/datepicker';
import { MatFormField, MatLabel } from '@angular/material/form-field';
import { MatIconModule } from '@angular/material/icon';
import { MatInputModule } from '@angular/material/input';
import { MatSnackBar } from '@angular/material/snack-bar';
import { MatStepperModule } from '@angular/material/stepper';
import { Router } from '@angular/router';

import { AppContext } from '../shared/app-context';
import { HealthyToolbarComponent } from '../shared/healthy-toolbar/healthy-toolbar.component';
import { User } from '../shared/user.model';
import { UserService } from '../shared/user.service';
import { UserLoginForm } from './user-login-form.model';

@Component({
  selector: 'app-register',
  providers: [provideNativeDateAdapter()],
  imports: [
    CommonModule,
    ReactiveFormsModule,
    MatFormField,
    MatInputModule,
    MatLabel,
    MatIconModule,
    MatButtonModule,
    MatDatepickerModule,
    MatStepperModule,
    HealthyToolbarComponent,
  ],
  templateUrl: './register.component.html',
  styleUrl: './register.component.scss',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class RegisterComponent {

  hide = signal(true);
  maxDate: Date;
  minDate: Date;

  userInfoForm: FormGroup;
  userLoginForm: FormGroup<UserLoginForm>;

  constructor(private readonly formBuilder: FormBuilder,
              private readonly router: Router,
              private readonly snackbar: MatSnackBar,
              private readonly userService: UserService,
              private readonly app: AppContext) {

    this.maxDate = new Date(this.app.today.getFullYear() - 14, this.app.today.getMonth(), this.app.today.getDate());
    this.minDate = new Date(this.app.today.getFullYear() - 100, 1, 1);

    this.userInfoForm = this.formBuilder.group({
      name: new FormControl('', [Validators.required]),
      height: new FormControl(null, [Validators.required]),
      weight: new FormControl(null, [Validators.required]),
      birthDate: new FormControl(null, [Validators.required]),
    });

    this.userLoginForm = this.formBuilder.group<UserLoginForm>({
      email: new FormControl('', { nonNullable: true, validators: [Validators.required, Validators.email] }),
      password: new FormControl('', {
        nonNullable: true,
        validators: [
          Validators.required,
          Validators.minLength(8),
          Validators.pattern(/(?=.*\d)(?=.*[a-z])(?=.*[A-Z]).{8,}/),
        ],
      }),
      confirmPassword: new FormControl('', {
        nonNullable: true,
        validators: [
          Validators.required,
          Validators.minLength(8),
          Validators.pattern(/(?=.*\d)(?=.*[a-z])(?=.*[A-Z]).{8,}/),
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
      birthDate: this.userInfoForm.value.birthDate,
      email: this.userLoginForm.value.email,
      password: this.userLoginForm.value.password,
    };

    this.userService.register(user)
      .subscribe({
        next: () => {
          this.snackbar.open('Registrado com sucesso');
          this.router.navigate(['../']);
        },
        error: () => {
          this.snackbar.open('Algo deu errado');
        },
      });
  }

  toggleHide(event: MouseEvent) {
    this.hide.set(!this.hide());
    event.stopPropagation();
  }
}
