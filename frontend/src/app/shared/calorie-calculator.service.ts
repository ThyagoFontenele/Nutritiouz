import { Injectable } from '@angular/core';
import { UserActivityLevel, UserGenderType } from '../user/user';

export interface CalorieCalculationParams {
  weight: number;
  height: number;
  age: number;
  gender: UserGenderType;
  activityLevel: UserActivityLevel;
}

@Injectable({
  providedIn: 'root'
})
export class UserDataCalculatorService {

  calculateDailyCalories(params: CalorieCalculationParams): number {
    const { weight, height, age, gender, activityLevel } = params;

    let bmr: number;
    if (gender === UserGenderType.Male) {
      bmr = (10 * weight) + (6.25 * height) - (5 * age) + 5;
    } else {
      bmr = (10 * weight) + (6.25 * height) - (5 * age) - 161;
    }

    const activityMultipliers = {
      [UserActivityLevel.NoActivity]: 1.25,
      [UserActivityLevel.ModerateActivity]: 1.35,
      [UserActivityLevel.IntenseActivity]: 1.5,
    };
    const calorieTarget = bmr * (activityMultipliers[activityLevel] || 1.2);

    return Math.round(calorieTarget);
  }

  calculateAge(birthDate: Date): number {
    const today = new Date();
    let age = today.getFullYear() - birthDate.getFullYear();
    const monthDiff = today.getMonth() - birthDate.getMonth();
    
    if (monthDiff < 0 || (monthDiff === 0 && today.getDate() < birthDate.getDate())) {
      age--;
    }
    
    return age;
  }
}
