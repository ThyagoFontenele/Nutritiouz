import { ChangeDetectionStrategy, Component, signal, inject } from '@angular/core';
import { FormBuilder, FormControl, FormGroup, ReactiveFormsModule, Validators } from '@angular/forms';
import { MatButtonModule } from '@angular/material/button';
import { MatFormField, MatLabel } from '@angular/material/form-field';
import { MatIconModule } from '@angular/material/icon';
import { MatInputModule } from '@angular/material/input';
import { MatSnackBar } from '@angular/material/snack-bar';
import { MatStepperModule } from '@angular/material/stepper';
import { Router } from '@angular/router';

import { NutritionistService } from '../nutritionist/nutritionist.service';
import { NutritiouzToolbarComponent } from '../shared/nutritiouz-toolbar/nutritiouz-toolbar.component';

@Component({
  selector: 'app-nutritionist-register',
  templateUrl: './nutritionist-register.component.html',
  styleUrl: './nutritionist-register.component.scss',
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [
    ReactiveFormsModule,
    MatFormField,
    MatInputModule,
    MatLabel,
    MatIconModule,
    MatButtonModule,
    MatStepperModule,
    NutritiouzToolbarComponent,
  ],
})
export class NutritionistRegisterComponent {

  readonly #formBuilder = inject(FormBuilder);
  readonly #router = inject(Router);
  readonly #snackbar = inject(MatSnackBar);
  readonly #nutritionistService = inject(NutritionistService);

  hide = signal(true);

  personalForm: FormGroup;
  credentialsForm: FormGroup;

  constructor() {
    this.personalForm = this.#formBuilder.group({
      name: new FormControl('', [Validators.required]),
      phone: new FormControl('', [Validators.required]),
      crn: new FormControl('', [Validators.required]),
    });

    this.credentialsForm = this.#formBuilder.group({
      email: new FormControl('', [Validators.required, Validators.email]),
      password: new FormControl('', [Validators.required, Validators.minLength(6)]),
      confirmPassword: new FormControl('', [Validators.required, Validators.minLength(6)]),
    });

    this.credentialsForm.controls['password'].valueChanges.subscribe(value => {
      if (value !== this.credentialsForm.value.confirmPassword) {
        this.credentialsForm.controls['confirmPassword'].setErrors({ notEqual: true });
        return;
      }
      this.credentialsForm.controls['confirmPassword'].setErrors(null);
    });

    this.credentialsForm.controls['confirmPassword'].valueChanges.subscribe(value => {
      if (value !== this.credentialsForm.value.password) {
        this.credentialsForm.controls['confirmPassword'].setErrors({ notEqual: true });
        return;
      }
      this.credentialsForm.controls['confirmPassword'].setErrors(null);
    });
  }

  register(): void {
    this.#nutritionistService.register({
      name: this.personalForm.value.name,
      phone: this.personalForm.value.phone,
      crn: this.personalForm.value.crn,
      email: this.credentialsForm.value.email,
      password: this.credentialsForm.value.password,
    }).subscribe({
      next: () => {
        this.#snackbar.open('Cadastro realizado com sucesso!');
        this.#router.navigate(['/auth/login']);
      },
      error: (err) => {
        const msg = err?.error?.message ?? 'Algo deu errado';
        this.#snackbar.open(msg);
      },
    });
  }

  toggleHide(event: MouseEvent): void {
    this.hide.set(!this.hide());
    event.stopPropagation();
  }
}
