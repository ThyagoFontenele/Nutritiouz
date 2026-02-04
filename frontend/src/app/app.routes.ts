import { Routes } from '@angular/router';
import { UserDayComponent } from './user/user-day/user-day.component';
import { LoginComponent } from './login/login.component';
import { RegisterComponent } from './register/register.component';
import { loginGuard } from './guards/login.guard';
import { authGuard } from './guards/auth.guard';
import { UserMealFormComponent } from './user/user-meal-form/user-meal-form.component';

export const routes: Routes = [
  {
    path: 'auth/login',
    component: LoginComponent,
    canActivate: [loginGuard],
  },
  {
    path: 'auth/register',
    component: RegisterComponent,
    canActivate: [loginGuard],
  },
  {
    path: '',
    component: UserDayComponent,
    canActivate: [authGuard],
  },
  {
    path: 'user-meal/new',
    component: UserMealFormComponent
  },
  {
    path: '**',
    redirectTo: '',
  },
];
