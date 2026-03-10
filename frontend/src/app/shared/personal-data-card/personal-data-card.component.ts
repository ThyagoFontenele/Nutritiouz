import { ChangeDetectionStrategy, Component, input } from '@angular/core';
import { MatCardModule } from '@angular/material/card';
import { MatDividerModule } from '@angular/material/divider';
import { MatIconModule } from '@angular/material/icon';
import { MatListModule } from '@angular/material/list';

import {
  User,
  UserGenderType,
} from '../../user/user';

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
}
