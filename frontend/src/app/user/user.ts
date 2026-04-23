export enum UserGenderType {
  Male = 1,
  Female,
}

export enum UserActivityLevel {
  NoActivity = 1,
  ModerateActivity,
  IntenseActivity,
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
  caloriesBurned?: number;
  allergies?: string;
  gender?: UserGenderType;
  birthDate?: Date;
  activityLevel?: UserActivityLevel;
  goal?: UserGoal;
  dietType?: UserDietType;
}
