import { Routes } from '@angular/router';
import { HomeComponent } from './home/home.component';
import { LoginComponent } from './login/login.component';
import { RegisterComponent } from './register/register.component';
import { loginGuard } from './guards/login.guard';
import { authGuard } from './guards/auth.guard';
import { UserFoodFormComponent } from './user-food/user-food-form/user-food-form.component';

export const routes: Routes = [
  {
    path: '',
    component: LoginComponent,
    canActivate: [loginGuard],
  },
  {
    path: 'register',
    component: RegisterComponent,
    canActivate: [loginGuard],
  },
  {
    path: 'home',
    component: HomeComponent,
    canActivate: [authGuard],
  },
    {
    path: 'user-food/new',
    component: UserFoodFormComponent
  },
  {
    path: '**',
    redirectTo: '',
  },
];
