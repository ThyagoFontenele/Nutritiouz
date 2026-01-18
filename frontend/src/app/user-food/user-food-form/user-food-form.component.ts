import { Component, inject } from '@angular/core';
import { CommonModule } from '@angular/common';
import { FormBuilder, FormGroup, ReactiveFormsModule, Validators } from '@angular/forms';
import { Router } from '@angular/router';
import { MatCardModule } from '@angular/material/card';
import { MatFormFieldModule } from '@angular/material/form-field';
import { MatInputModule } from '@angular/material/input';
import { MatButtonModule } from '@angular/material/button';
import { MatIconModule } from '@angular/material/icon';
import { NutritiouzToolbarComponent } from '../../shared/nutritiouz-toolbar/nutritiouz-toolbar.component';

@Component({
  selector: 'app-user-food-form',
  standalone: true,
  imports: [
    CommonModule,
    ReactiveFormsModule,
    MatCardModule,
    MatFormFieldModule,
    MatInputModule,
    MatButtonModule,
    MatIconModule,
    NutritiouzToolbarComponent
  ],
  templateUrl: './user-food-form.component.html',
  styleUrls: ['./user-food-form.component.scss']
})
export class UserFoodFormComponent {
  private fb = inject(FormBuilder);
  private router = inject(Router);

  mealForm: FormGroup = this.fb.group({
    name: ['', [Validators.required, Validators.minLength(3)]],
    calories: [0, [Validators.required, Validators.min(1)]],
    protein: [0, [Validators.required, Validators.min(0)]],
    carbs: [0, [Validators.required, Validators.min(0)]],
    fats: [0, [Validators.required, Validators.min(0)]]
  });

  onSubmit(): void {
    if (this.mealForm.valid) {
      console.log('Refeição registrada:', this.mealForm.value);
      // Aqui você adicionaria a lógica para salvar no backend
      this.router.navigate(['/home']);
    }
  }

  onCancel(): void {
    this.router.navigate(['/home']);
  }
}
