import { DestroyRef, inject, Injectable } from '@angular/core';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';
import { FormControl, FormGroup, Validators } from '@angular/forms';
import { merge } from 'rxjs';

import { User, UserActivityLevel, UserDietType, UserGenderType, UserGoal } from '../user/user';
import { UserDataCalculatorService } from './calorie-calculator.service';
import {
  UserInfoFormControls,
  UserPasswordFormControls,
  UserPreferencesFormControls,
} from './user-forms.model';

@Injectable({
  providedIn: 'root',
})
export class UserFormService {
  readonly #calculator = inject(UserDataCalculatorService);

  buildUserInfoForm(user?: User): FormGroup<UserInfoFormControls> {
    return new FormGroup<UserInfoFormControls>({
      name: new FormControl<string | null>(user?.name ?? null, Validators.required),
      height: new FormControl<number | null>(user?.height ?? null, Validators.required),
      weight: new FormControl<number | null>(user?.weight ?? null, Validators.required),
      gender: new FormControl<UserGenderType | null>(user?.gender ?? null, Validators.required),
      birthDate: new FormControl<Date | null>(user?.birthDate ?? null, Validators.required),
    });
  }

  buildUserPreferencesForm(user?: User): FormGroup<UserPreferencesFormControls> {
    return new FormGroup<UserPreferencesFormControls>({
      activityLevel: new FormControl<UserActivityLevel | null>(user?.activityLevel ?? null, Validators.required),
      goal: new FormControl<UserGoal | null>(user?.goal ?? null, Validators.required),
      caloriesTarget: new FormControl<number | null>(user?.caloriesTarget ?? null),
      caloriesBurned: new FormControl<number | null>(user?.caloriesBurned ?? null),
      dietType: new FormControl<UserDietType | null>(user?.dietType ?? null, Validators.required),
      allergies: new FormControl<string | null>(user?.allergies ?? null),
    });
  }

  buildUserPasswordForm(): FormGroup<UserPasswordFormControls> {
    return new FormGroup<UserPasswordFormControls>({
      password: new FormControl('', { nonNullable: true }),
      confirmPassword: new FormControl('', { nonNullable: true }),
    });
  }

  setupCaloriesCalculation(
    infoForm: FormGroup<UserInfoFormControls>,
    preferencesForm: FormGroup<UserPreferencesFormControls>,
    destroyRef: DestroyRef,
  ): void {
    const calculate = () => {
      const height = infoForm.controls.height.value;
      const weight = infoForm.controls.weight.value;
      const birthDate = infoForm.controls.birthDate.value;
      const gender = infoForm.controls.gender.value;
      const activityLevel = preferencesForm.controls.activityLevel.value;
      const goal = preferencesForm.controls.goal.value;

      if (!height || !weight || !birthDate || !gender || !activityLevel || !goal) return;

      const age = this.#calculator.calculateAge(new Date(birthDate));
      const calories = this.#calculator.calculateDailyCalories({ weight, height, age, gender, activityLevel });

      let caloriesTarget = calories;
      if (goal === UserGoal.LoseWeight) caloriesTarget -= 500;
      else if (goal === UserGoal.GainWeight) caloriesTarget += 500;

      preferencesForm.controls.caloriesBurned.setValue(calories, { emitEvent: false });
      preferencesForm.controls.caloriesTarget.setValue(caloriesTarget, { emitEvent: false });
    };

    merge(
      infoForm.valueChanges,
      preferencesForm.controls.activityLevel.valueChanges,
      preferencesForm.controls.goal.valueChanges,
    )
      .pipe(takeUntilDestroyed(destroyRef))
      .subscribe(calculate);
  }

  setupPasswordValidation(
    form: FormGroup<UserPasswordFormControls>,
    destroyRef: DestroyRef,
  ): void {
    form.controls.password.valueChanges
      .pipe(takeUntilDestroyed(destroyRef))
      .subscribe(value => {
        const confirm = form.controls.confirmPassword.value;
        if (value && confirm && value !== confirm) {
          form.controls.confirmPassword.setErrors({ notEqual: true });
        } else if (!value && !confirm) {
          form.controls.confirmPassword.setErrors(null);
        } else if (value && confirm && value === confirm) {
          form.controls.confirmPassword.setErrors(null);
        }
      });

    form.controls.confirmPassword.valueChanges
      .pipe(takeUntilDestroyed(destroyRef))
      .subscribe(value => {
        const password = form.controls.password.value;
        if (value && password && value !== password) {
          form.controls.confirmPassword.setErrors({ notEqual: true });
        } else if (!value && !password) {
          form.controls.confirmPassword.setErrors(null);
        } else if (value && password && value === password) {
          form.controls.confirmPassword.setErrors(null);
        }
      });
  }
}
