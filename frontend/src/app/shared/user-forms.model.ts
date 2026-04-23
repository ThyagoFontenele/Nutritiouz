import { FormControl } from '@angular/forms';

import { UserActivityLevel, UserDietType, UserGenderType, UserGoal } from '../user/user';

export interface UserInfoFormControls {
  name: FormControl<string | null>;
  height: FormControl<number | null>;
  weight: FormControl<number | null>;
  gender: FormControl<UserGenderType | null>;
  birthDate: FormControl<Date | null>;
}

export interface UserPreferencesFormControls {
  activityLevel: FormControl<UserActivityLevel | null>;
  goal: FormControl<UserGoal | null>;
  caloriesTarget: FormControl<number | null>;
  caloriesBurned: FormControl<number | null>;
  dietType: FormControl<UserDietType | null>;
  allergies: FormControl<string | null>;
}

export interface UserPasswordFormControls {
  password: FormControl<string>;
  confirmPassword: FormControl<string>;
}
