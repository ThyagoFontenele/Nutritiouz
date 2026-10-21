import { AsyncPipe } from '@angular/common';
import { Component, inject } from '@angular/core';
import { FormsModule } from '@angular/forms';
import { MatAutocompleteModule, MatAutocompleteSelectedEvent, MatAutocompleteTrigger } from '@angular/material/autocomplete';
import { MatButtonModule } from '@angular/material/button';
import { MAT_DIALOG_DATA, MatDialogActions, MatDialogContent, MatDialogRef, MatDialogTitle } from '@angular/material/dialog';
import { MatFormFieldModule } from '@angular/material/form-field';
import { MatInputModule } from '@angular/material/input';
import { Observable, of, Subject } from 'rxjs';
import { debounceTime, distinctUntilChanged, switchMap } from 'rxjs/operators';

import { UserMealService } from '../../user/user-meal.service';
import { Food } from '../food';

export interface FoodReplaceDialogData {
  foodName?: string;
}

export interface FoodReplaceDialogResult {
  foodName: string;
  /** Alimento cadastrado escolhido no autocomplete, quando houver. */
  food: Food | null;
  reason: string | null;
}

@Component({
  selector: 'app-food-replace-dialog',
  imports: [
    MatDialogTitle,
    MatDialogContent,
    MatDialogActions,
    MatButtonModule,
    MatFormFieldModule,
    MatInputModule,
    MatAutocompleteModule,
    FormsModule,
    AsyncPipe
  ],
  templateUrl: './food-replace-dialog.component.html',
  styleUrl: './food-replace-dialog.component.scss'
})
export class FoodReplaceDialogComponent {
  readonly data = inject<FoodReplaceDialogData>(MAT_DIALOG_DATA);
  readonly #dialogRef = inject(MatDialogRef<FoodReplaceDialogComponent>);
  readonly #userMealService = inject(UserMealService);

  foodName = this.data.foodName ?? '';
  reason = '';
  selectedFood: Food | null = null;

  readonly #search$ = new Subject<string>();
  readonly filteredFoods$: Observable<Food[]> = this.#search$.pipe(
    debounceTime(300),
    distinctUntilChanged(),
    switchMap(value => value.length < 3 ? of([]) : this.#userMealService.searchFood(value))
  );

  get hasPreFilledName(): boolean {
    return !!this.data.foodName;
  }

  onFoodNameChange(value: string | Food): void {
    if (typeof value !== 'string') return;
    this.foodName = value;
    this.selectedFood = null;
    this.#search$.next(value.trim());
  }

  selectFood(event: MatAutocompleteSelectedEvent): void {
    const food: Food = event.option.value;
    this.selectedFood = food;
    this.foodName = food.name;
  }

  displayFoodName(food: Food | string | null): string {
    return typeof food === 'string' ? food : food?.name ?? '';
  }

  closeAutocomplete(trigger: MatAutocompleteTrigger): void {
    setTimeout(() => trigger.closePanel(), 300);
  }

  confirm(): void {
    const name = this.foodName.trim();
    if (!name) return;
    const food = this.selectedFood?.name === name ? this.selectedFood : null;
    this.#dialogRef.close({ foodName: name, food, reason: this.reason || null } satisfies FoodReplaceDialogResult);
  }

  close(): void {
    this.#dialogRef.close(null);
  }
}
