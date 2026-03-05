import { ChangeDetectionStrategy, Component, inject } from '@angular/core';
import { MatButtonModule } from '@angular/material/button';
import { MatCardModule } from '@angular/material/card';
import { MatDividerModule } from '@angular/material/divider';
import { MatIconModule } from '@angular/material/icon';
import { MatListModule } from '@angular/material/list';
import { Router } from '@angular/router';

import { AppContext } from '../../app-context';
import {
  User,
  UserActivityLevel,
  UserDietType,
  UserGenderType,
  UserGoal,
} from '../user';
import { NutritiouzToolbarComponent } from '../../shared/nutritiouz-toolbar/nutritiouz-toolbar.component';

@Component({
  selector: 'app-user-profile',
  templateUrl: './user-profile.component.html',
  styleUrl: './user-profile.component.scss',
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [
    MatButtonModule,
    MatCardModule,
    MatDividerModule,
    MatIconModule,
    MatListModule,
    NutritiouzToolbarComponent,
  ],
})
export class UserProfileComponent {
  readonly #router = inject(Router);
  readonly #app = inject(AppContext);

  get user(): User {
    return this.#app.user!;
  }

  genderLabel(gender?: UserGenderType): string {
    const map: Record<number, string> = { 1: 'Masculino', 2: 'Feminino' };
    return gender != null ? (map[gender] ?? '—') : '—';
  }

  activityLabel(level?: UserActivityLevel): string {
    const map: Record<number, string> = {
      1: 'Nenhuma atividade física',
      2: 'Atividade física moderada',
      3: 'Atividade física intensa',
    };
    return level != null ? (map[level] ?? '—') : '—';
  }

  goalLabel(goal?: UserGoal): string {
    const map: Record<number, string> = {
      1: 'Perder peso',
      2: 'Manter peso',
      3: 'Ganhar peso',
    };
    return goal != null ? (map[goal] ?? '—') : '—';
  }

  dietLabel(diet?: UserDietType): string {
    const map: Record<number, string> = {
      1: 'Tradicional',
      2: 'Vegetariana',
      3: 'Vegana',
    };
    return diet != null ? (map[diet] ?? '—') : '—';
  }

  birthDateFormatted(date?: Date): string {
    if (!date) return '—';
    return new Date(date).toLocaleDateString('pt-BR');
  }

  goToEdit(): void {
    this.#router.navigate(['/profile/edit']);
  }
}
