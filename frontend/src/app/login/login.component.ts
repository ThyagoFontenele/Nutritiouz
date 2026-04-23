import { Component, signal, inject } from '@angular/core';
import { FormControl, FormGroup, ReactiveFormsModule, Validators } from '@angular/forms';
import { MatButtonModule } from '@angular/material/button';
import { MatSlideToggleModule } from '@angular/material/slide-toggle';
import { MatCardModule } from '@angular/material/card';
import { MatFormField, MatLabel } from '@angular/material/form-field';
import { MatIconModule } from '@angular/material/icon';
import { MatInputModule } from '@angular/material/input';
import { MatSnackBar } from '@angular/material/snack-bar';
import { Router, RouterLink } from '@angular/router';

import { LoginService } from './login.service';
import { AppContext } from '../app-context';
import { NutritiouzToolbarComponent } from '../shared/nutritiouz-toolbar/nutritiouz-toolbar.component';
import { MatDivider } from '@angular/material/divider';

@Component({
  selector: 'app-login',
  imports: [
    RouterLink,
    ReactiveFormsModule,
    MatFormField,
    MatInputModule,
    MatLabel,
    MatIconModule,
    MatCardModule,
    MatButtonModule,
    MatSlideToggleModule,
    NutritiouzToolbarComponent,
    MatDivider
  ],
  templateUrl: './login.component.html',
  styleUrl: './login.component.scss',
})
export class LoginComponent {

  readonly #loginService = inject(LoginService);
  readonly #snackbar = inject(MatSnackBar);
  readonly #router = inject(Router);
  readonly #app = inject(AppContext);

  hide = signal(true);
  isNutritionist = signal(false);
  form: FormGroup;

  constructor() {
    this.form = new FormGroup({
      email: new FormControl('', [Validators.required, Validators.email]),
      password: new FormControl('', [Validators.required]),
    });
  }

  signIn(): void {
    if (this.isNutritionist()) {
      this.#loginService.nutritionistSignIn(this.form.value)
        .subscribe({
          next: nutritionist => {
            this.#app.setNutritionist(nutritionist);
            this.#router.navigate(['/nutritionist/patients']);
          },
          error: () => {
            this.#snackbar.open('Senha e/ou email inválidos');
          },
        });
    } else {
      this.#loginService.signIn(this.form.value)
        .subscribe({
          next: user => {
            this.#app.setUser(user);
            this.#router.navigate(['']);
          },
          error: () => {
            this.#snackbar.open('Senha e/ou email inválidos');
          },
        });
    }
  }

  toggleHide(event: MouseEvent) {
    this.hide.set(!this.hide());
    event.stopPropagation();
  }
}
