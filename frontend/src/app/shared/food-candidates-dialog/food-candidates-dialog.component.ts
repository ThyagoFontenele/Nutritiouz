import { CommonModule } from '@angular/common';
import { Component, inject } from '@angular/core';
import {
  FormArray,
  FormBuilder,
  FormControl,
  ReactiveFormsModule,
  ValidationErrors,
  ValidatorFn,
  Validators,
} from '@angular/forms';
import { MatButtonModule } from '@angular/material/button';
import {
  MatDialogActions,
  MatDialogContent,
  MatDialogRef,
  MatDialogTitle,
} from '@angular/material/dialog';
import { MatFormFieldModule } from '@angular/material/form-field';
import { MatIconModule } from '@angular/material/icon';
import { MatInputModule } from '@angular/material/input';

@Component({
  selector: 'app-food-candidates-dialog',
  imports: [
    CommonModule,
    ReactiveFormsModule,
    MatDialogTitle,
    MatDialogContent,
    MatDialogActions,
    MatFormFieldModule,
    MatInputModule,
    MatButtonModule,
    MatIconModule,
  ],
  templateUrl: './food-candidates-dialog.component.html',
  styleUrl: './food-candidates-dialog.component.scss',
})
export class FoodCandidatesDialogComponent {
  readonly #dialogRef = inject(MatDialogRef<FoodCandidatesDialogComponent>);
  readonly #fb = inject(FormBuilder);

  readonly form = this.#fb.group({
    foods: this.#fb.array(
      [this.createFoodControl(), this.createFoodControl()],
      { validators: [this.foodsLengthValidator(2, 10)] }
    ),
  });

  get foodsArray(): FormArray<FormControl<string | null>> {
    return this.form.controls.foods;
  }

  addFood(): void {
    if (!this.canAddFood()) {
      return;
    }

    this.foodsArray.push(this.createFoodControl());
    this.foodsArray.markAsTouched();
    this.foodsArray.updateValueAndValidity();
  }

  removeFood(index: number): void {
    if (!this.canRemoveFood()) {
      return;
    }

    this.foodsArray.removeAt(index);
    this.foodsArray.markAsTouched();
    this.foodsArray.updateValueAndValidity();
  }

  canAddFood(): boolean {
    return this.foodsArray.length < 10;
  }

  canRemoveFood(): boolean {
    return this.foodsArray.length > 2;
  }

  isFoodInvalid(index: number): boolean {
    const control = this.foodsArray.at(index);
    return !!control && control.invalid && (control.touched || control.dirty);
  }

  close(): void {
    this.#dialogRef.close();
  }

  submit(): void {
    this.form.markAllAsTouched();
    if (this.form.invalid) {
      return;
    }

    const foods = this.foodsArray.controls
      .map(control => String(control.value ?? '').trim())
      .filter(value => value.length > 0);

    if (foods.length < 2 || foods.length > 10) {
      return;
    }

    this.#dialogRef.close(foods);
  }

  private createFoodControl(): FormControl<string | null> {
    return this.#fb.control('', [Validators.required, Validators.pattern('.*\\S.*')]);
  }

  private foodsLengthValidator(min: number, max: number): ValidatorFn {
    return (control): ValidationErrors | null => {
      if (!(control instanceof FormArray)) {
        return null;
      }

      const errors: ValidationErrors = {};
      if (control.length < min) {
        errors['minItems'] = true;
      }
      if (control.length > max) {
        errors['maxItems'] = true;
      }

      return Object.keys(errors).length > 0 ? errors : null;
    };
  }
}
