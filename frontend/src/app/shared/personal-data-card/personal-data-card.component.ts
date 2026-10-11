import { ChangeDetectionStrategy, Component, input } from '@angular/core';
import { MatCardModule } from '@angular/material/card';
import { MatDividerModule } from '@angular/material/divider';
import { MatIconModule } from '@angular/material/icon';
import { MatListModule } from '@angular/material/list';

import {
  User,
  UserActivityLevel,
  UserDietType,
  UserGenderType,
  UserGoal,
} from '../../user/user';
import { formatWeight } from '../weight-format';

@Component({
  selector: 'app-personal-data-card',
  templateUrl: './personal-data-card.component.html',
  styleUrl: './personal-data-card.component.scss',
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [
    MatCardModule,
    MatDividerModule,
    MatIconModule,
    MatListModule,
  ],
})
export class PersonalDataCardComponent {
  user = input.required<User>();

  genderLabel(gender?: UserGenderType): string {
    const map: Record<number, string> = { 1: 'Masculino', 2: 'Feminino' };
    return gender != null ? (map[gender] ?? '—') : '—';
  }

  birthDateFormatted(date?: Date): string {
    if (!date) return '—';
    return new Date(date).toLocaleDateString('pt-BR');
  }

  weightFormatted(weight?: number): string {
    return weight ? formatWeight(weight) : '—';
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
}
