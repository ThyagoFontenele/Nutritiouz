import { Component, inject, Output, EventEmitter } from '@angular/core';
import { MatChipsModule } from '@angular/material/chips';
import { AppContext } from '../../app-context';
import { MatIcon } from '@angular/material/icon';
import { MatDatepickerModule } from '@angular/material/datepicker';
import { FormControl, FormsModule, ReactiveFormsModule } from '@angular/forms';

@Component({
  selector: 'app-datapicker-chip',
  imports: [
    MatChipsModule,
    MatDatepickerModule,
    FormsModule,
    ReactiveFormsModule,
    MatIcon
  ],
  templateUrl: './datapicker-chip.component.html',
  styleUrls: ['./datapicker-chip.component.scss'],
})
export class DatapickerChipComponent {
  readonly app = inject(AppContext);

  readonly date = new FormControl(this.app.today);

  @Output() dateChange = new EventEmitter<string>();

  day = this.app.today.toLocaleDateString('pt-BR', {
      day: '2-digit',
      month: '2-digit',
      year: 'numeric'
    });

  constructor() {
    this.date.valueChanges.subscribe(date => {
      if (!date) {
        return;
      }

      this.dateChange.emit(date.toISOString().split('T')[0]);
      this.day = date.toLocaleDateString('pt-BR', {
        day: '2-digit',
        month: '2-digit',
        year: 'numeric'
      });
    });
  }
}
