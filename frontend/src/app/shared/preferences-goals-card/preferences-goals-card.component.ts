import { ChangeDetectionStrategy, Component, input } from '@angular/core';
import { MatCardModule } from '@angular/material/card';
import { MatDividerModule } from '@angular/material/divider';
import { MatIconModule } from '@angular/material/icon';
import { MatListModule } from '@angular/material/list';

import {
  User,
  UserActivityLevel,
  UserDietType,
  UserGoal,
} from '../../user/user';

@Component({
  selector: 'app-preferences-goals-card',
  templateUrl: './preferences-goals-card.component.html',
  styleUrl: './preferences-goals-card.component.scss',
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [
    MatCardModule,
    MatDividerModule,
    MatIconModule,
    MatListModule,
  ],
})
export class PreferencesGoalsCardComponent {
  user = input.required<User>();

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
}
