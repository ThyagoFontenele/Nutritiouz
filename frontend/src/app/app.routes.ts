import { Routes } from '@angular/router';
import { UserDayComponent } from './user/user-day/user-day.component';
import { UserDashboardComponent } from './user/user-dashboard/user-dashboard.component';
import { UserWeightHistoryComponent } from './user/user-weight-history/user-weight-history.component';
import { LoginComponent } from './login/login.component';
import { RegisterComponent } from './register/register.component';
import { UserProfileComponent } from './user/user-profile/user-profile.component';
import { UserProfileEditComponent } from './user/user-profile/user-profile-edit/user-profile-edit.component';
import { loginGuard } from './guards/login.guard';
import { authGuard } from './guards/auth.guard';
import { nutritionistGuard } from './guards/nutritionist.guard';
import { unsavedChangesGuard } from './guards/unsaved-changes.guard';
import { UserMealFormComponent } from './user/shared/user-meal-form/user-meal-form.component';
import { NutritionistRegisterComponent } from './nutritionist-register/nutritionist-register.component';
import { PatientListComponent } from './nutritionist/patient-list/patient-list.component';
import { PatientDetailComponent } from './nutritionist/patient-detail/patient-detail.component';
import { PatientMealHistoryComponent } from './nutritionist/patient-meal-history/patient-meal-history.component';
import { PatientFoodsComponent } from './nutritionist/patient-foods/patient-foods.component';
import { NutritionistChatComponent } from './user/nutritionist-chat/nutritionist-chat.component';
import { PatientChatComponent } from './nutritionist/patient-chat/patient-chat.component';
import { ConsultationHistoryComponent } from './nutritionist/consultation/consultation-history/consultation-history.component';
import { ConsultationDetailComponent } from './nutritionist/consultation/consultation-detail/consultation-detail.component';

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
    path: 'auth/nutritionist/register',
    component: NutritionistRegisterComponent,
    canActivate: [loginGuard],
  },
  {
    path: 'nutritionist/patients',
    component: PatientListComponent,
    canActivate: [nutritionistGuard],
  },
  {
    // Antes de `patients/:id`, senão `new` é lido como id de paciente.
    // Reaproveita a tela de registro: `patientOfNutritionist` troca o endpoint
    // de destino e os textos, o formulário é o mesmo.
    path: 'nutritionist/patients/new',
    component: RegisterComponent,
    canActivate: [nutritionistGuard],
    data: { patientOfNutritionist: true },
  },
  {
    path: 'nutritionist/patients/:id',
    component: PatientDetailComponent,
    canActivate: [nutritionistGuard],
  },
  {
    path: 'nutritionist/patients/:id/meals',
    component: PatientMealHistoryComponent,
    canActivate: [nutritionistGuard],
  },
  {
    // Abaixo de `meals`: o voltar da toolbar (routerLink="..") volta para o
    // histórico de refeições, de onde a tela é aberta. `patientOfNutritionist`
    // faz o componente ler o paciente pelo `:id` em vez do usuário logado.
    path: 'nutritionist/patients/:id/meals/consumo-calorico',
    component: UserDashboardComponent,
    canActivate: [nutritionistGuard],
    data: { patientOfNutritionist: true },
  },
  {
    path: 'nutritionist/patients/:id/historico-peso',
    component: UserWeightHistoryComponent,
    canActivate: [nutritionistGuard],
    data: { patientOfNutritionist: true },
  },
  {
    path: 'nutritionist/patients/:id/foods',
    component: PatientFoodsComponent,
    canActivate: [nutritionistGuard],
  },
  {
    path: 'nutritionist/patients/:id/chat',
    component: PatientChatComponent,
    canActivate: [nutritionistGuard],
  },
  {
    path: 'nutritionist/patients/:id/consultations',
    component: ConsultationHistoryComponent,
    canActivate: [nutritionistGuard],
  },
  {
    path: 'nutritionist/patients/:id/consultations/:consultationId',
    component: ConsultationDetailComponent,
    canActivate: [nutritionistGuard],
    // Consulta é digitada durante o atendimento: sair sem salvar exige confirmação.
    canDeactivate: [unsavedChangesGuard],
  },
  {
    path: 'profile',
    component: UserProfileComponent,
    canActivate: [authGuard],
  },
  {
    path: 'profile/edit',
    component: UserProfileEditComponent,
    canActivate: [authGuard],
  },
  {
    path: '',
    component: UserDayComponent,
    canActivate: [authGuard],
  },
  {
    // Um segmento só: o voltar da toolbar (routerLink="..") leva para a home.
    path: 'consumo-calorico',
    component: UserDashboardComponent,
    canActivate: [authGuard],
  },
  {
    // Um segmento só: o voltar da toolbar (routerLink="..") leva para a home.
    path: 'historico-peso',
    component: UserWeightHistoryComponent,
    canActivate: [authGuard],
  },
  {
    // Um segmento só: o voltar da toolbar (routerLink="..") leva para a home.
    path: 'chat-nutricionista',
    component: NutritionistChatComponent,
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
