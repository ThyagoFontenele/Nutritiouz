import { Component, inject, OnInit, OnDestroy } from '@angular/core';
import { CommonModule } from '@angular/common';
import { FormBuilder, FormControl, FormGroup, ReactiveFormsModule, Validators } from '@angular/forms';
import { MatButtonModule } from '@angular/material/button';
import {
  MatDialogActions,
  MatDialogContent,
  MatDialogRef,
  MatDialogTitle,
} from '@angular/material/dialog';
import { MatFormFieldModule } from '@angular/material/form-field';
import { MatInputModule } from '@angular/material/input';
import { MatIconModule } from '@angular/material/icon';
import {
  MatAutocompleteModule,
  MatAutocompleteSelectedEvent,
  MatAutocompleteTrigger,
} from '@angular/material/autocomplete';
import { Observable, of, Subject } from 'rxjs';
import { debounceTime, distinctUntilChanged, switchMap, takeUntil } from 'rxjs/operators';
import { Food } from '../food';
import { UserMealService } from '../../user/user-meal.service';
import { FoodForm } from '../food-form';

export interface FoodCalorieSwapDialogResult {
  sourceName: string;
  sourceWeight: number;
  sourceCalories: number;
  targetName: string;
}

@Component({
  selector: 'app-food-calorie-swap-dialog',
  imports: [
    CommonModule,
    ReactiveFormsModule,
    MatDialogTitle,
    MatDialogContent,
    MatDialogActions,
    MatButtonModule,
    MatFormFieldModule,
    MatInputModule,
    MatIconModule,
    MatAutocompleteModule,
  ],
  templateUrl: './food-calorie-swap-dialog.component.html',
  styleUrl: './food-calorie-swap-dialog.component.scss',
})
export class FoodCalorieSwapDialogComponent implements OnInit, OnDestroy {
  readonly #fb = inject(FormBuilder);
  readonly #dialogRef = inject(MatDialogRef<FoodCalorieSwapDialogComponent>);
  readonly #userMealService = inject(UserMealService);

  form = this.#fb.group<{
    food: FormGroup<FoodForm>,
    targetFoodName: FormControl<string | null>
  }>({
    food: this.#fb.group({
      id: new FormControl<number | null>(null),
      name: new FormControl<string | null>(null, [Validators.required, Validators.minLength(3)]),
      weight: new FormControl<number | null>(null, [Validators.required, Validators.min(1)]),
      calories: new FormControl<number | null>(null, [Validators.required, Validators.min(0)]),
    }),
    targetFoodName: new FormControl<string | null>(null, [Validators.required, Validators.minLength(3)]),
  });

  filteredSourceFoods$!: Observable<Food[]>;

  readonly #destroy$ = new Subject<void>();

  ngOnInit(): void {
    this.filteredSourceFoods$ = this.form.controls.food.controls.name.valueChanges.pipe(
      takeUntil(this.#destroy$),
      debounceTime(300),
      distinctUntilChanged(),
      switchMap(value => {
        if (!value || value.length < 3) return of([]);
        return this.#userMealService.searchFood(value);
      })
    );
  }

  ngOnDestroy(): void {
    this.#destroy$.next();
    this.#destroy$.complete();
  }

  selectSourceFood(event: MatAutocompleteSelectedEvent): void {
    const food: Food = event.option.value;
    this.form.controls.food.controls.name.setValue(food.name);
    this.form.controls.food.controls.weight.setValue(food.weight);
    this.form.controls.food.controls.calories.setValue(food.calories);
  }

  displayFoodName(food: Food | string): string {
    return typeof food === 'string' ? food : food?.name ?? '';
  }

  closeAutocomplete(trigger: MatAutocompleteTrigger): void {
    setTimeout(() => trigger.closePanel(), 300);
  }

  confirm(): void {
    if (!this.form.valid) return;

    const food = this.form.controls.food;
    const targetName = this.form.controls.targetFoodName.value;

    this.#dialogRef.close({
      sourceName: food.controls.name.value!.trim(),
      sourceWeight: food.controls.weight.value!,
      sourceCalories: food.controls.calories.value!,
      targetName: targetName!.trim(),
    } satisfies FoodCalorieSwapDialogResult);
  }

  close(): void {
    this.#dialogRef.close(null);
  }
}
