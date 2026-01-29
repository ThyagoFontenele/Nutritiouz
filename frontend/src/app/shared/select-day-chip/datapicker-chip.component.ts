import { Component, inject } from '@angular/core';
import { MatChipsModule } from '@angular/material/chips';
import { AppContext } from '../../app-context';
import { MatIcon } from '@angular/material/icon';
import { MatDatepickerModule } from '@angular/material/datepicker';
import { FormControl, FormsModule, ReactiveFormsModule } from '@angular/forms';
import { toSignal } from '@angular/core/rxjs-interop';
import { map } from 'rxjs/operators';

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

  day = toSignal(
    this.date.valueChanges.pipe(
      map(date => date?.toLocaleDateString('pt-BR', {
        day: '2-digit',
        month: '2-digit',
        year: 'numeric'
      }) ?? ''),
    ),
    { initialValue: this.app.today.toLocaleDateString('pt-BR', {
      day: '2-digit',
      month: '2-digit',
      year: 'numeric'
    }) }
  );
}
