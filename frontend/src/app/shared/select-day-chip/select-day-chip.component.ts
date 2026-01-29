import { Component, inject } from '@angular/core';
import { MatChipsModule } from '@angular/material/chips';
import { AppContext } from '../../app-context';
import { MatIcon } from '@angular/material/icon';

@Component({
  selector: 'app-select-day-chip',
  imports: [
    MatChipsModule,
    MatIcon
  ],
  templateUrl: './select-day-chip.component.html',
  styleUrl: './select-day-chip.component.scss',
})
export class SelectDayChipComponent {
  readonly app = inject(AppContext);

  todayString = this.app.today.toLocaleDateString('pt-BR', {
    day: '2-digit',
    month: '2-digit',
    year: 'numeric'
  });
}
