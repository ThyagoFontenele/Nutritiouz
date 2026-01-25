export enum UserGenderType {
  Male = 1,
  Female,
}

export enum UserActivityLevel {
  Sedentary = 1,
  LightlyActive,
  ModeratelyActive,
  VeryActive,
}

export enum UserGoal {
  LoseWeight = 1,
  MaintainWeight,
  GainWeight,
}

export enum UserDietType {
  Traditional = 1,
  Vegetarian,
  Vegan,
}

export interface User {
  id?: number;
  name?: string;
  email?: string;
  password?: string;
  height?: number;
  weight?: number;
  caloriesTarget: number;
  description?: string;
  preferences?: string;
  allergies?: string;
  gender?: UserGenderType;
  birthDate?: Date;
  activityLevel?: UserActivityLevel;
  goal?: UserGoal;
  dietType?: UserDietType;
}
