import { CommonModule } from '@angular/common';
import { Component, signal } from '@angular/core';
import { FormControl, FormGroup, ReactiveFormsModule, Validators } from '@angular/forms';
import { MatButtonModule } from '@angular/material/button';
import { MatCardModule } from '@angular/material/card';
import { MatFormField, MatLabel } from '@angular/material/form-field';
import { MatIconModule } from '@angular/material/icon';
import { MatInputModule } from '@angular/material/input';
import { MatSnackBar } from '@angular/material/snack-bar';
import { Router, RouterLink } from '@angular/router';

import { HealthyToolbarComponent } from '../shared/healthy-toolbar/healthy-toolbar.component';
import { LoginService } from './login.service';

@Component({
  selector: 'app-login',
  imports: [
    CommonModule,
    RouterLink,
    ReactiveFormsModule,
    MatFormField,
    MatInputModule,
    MatLabel,
    MatIconModule,
    MatCardModule,
    MatButtonModule,
    HealthyToolbarComponent,
  ],
  templateUrl: './login.component.html',
  styleUrl: './login.component.scss',
})
export class LoginComponent {

  hide = signal(true);
  form: FormGroup;

  constructor(private readonly loginService: LoginService,
              private readonly snackbar: MatSnackBar,
              private readonly router: Router) {
    this.form = new FormGroup({
      email: new FormControl('', [Validators.required, Validators.email]),
      password: new FormControl('', [Validators.required]),
    });
  }

  signIn(): void {
    this.loginService.signIn(this.form.value)
      .subscribe({
        next: () => {
          localStorage.setItem('authenticated', 'true');
          this.router.navigate(['/home']);
        },
        error: () => {
          this.snackbar.open('Senha e/ou email inválidos');
        },
      });
  }

  toggleHide(event: MouseEvent) {
    this.hide.set(!this.hide());
    event.stopPropagation();
  }
}
