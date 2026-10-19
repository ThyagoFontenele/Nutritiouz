import { Component, inject, input, OnInit, output, signal } from '@angular/core';
import { MatIconModule } from '@angular/material/icon';
import { MatProgressSpinnerModule } from '@angular/material/progress-spinner';

import { NutritionistService } from '../../nutritionist.service';
import { SnackbarService } from '../../../shared/snackbar.service';
import { AiInteractionCardComponent } from '../../../shared/ai-interaction-card/ai-interaction-card.component';
import { AiHistoryEntry } from '../../../shared/ai-history.model';
import { AiFeedbackControlsComponent } from './ai-feedback-controls/ai-feedback-controls.component';

@Component({
  selector: 'app-ai-history-tab',
  templateUrl: './ai-history-tab.component.html',
  styleUrl: './ai-history-tab.component.scss',
  imports: [
    MatIconModule,
    MatProgressSpinnerModule,
    AiInteractionCardComponent,
    AiFeedbackControlsComponent,
  ],
})
export class AiHistoryTabComponent implements OnInit {
  readonly #nutritionistService = inject(NutritionistService);
  readonly #snackbar = inject(SnackbarService);

  patientId = input.required<number>();
  /** O histórico mostrado foi marcado como visto: o badge da aba pode sumir. */
  seen = output<void>();
  entries = signal<AiHistoryEntry[]>([]);
  loading = signal(true);

  ngOnInit(): void {
    this.reload();
  }

  /**
   * Carrega a lista e, só depois de mostrá-la, marca como visto. O detalhe do
   * paciente cria esta aba só quando ela é aberta (`matTabContent`), então
   * abrir a aba basta — e nada é marcado sem ela estar na tela.
   */
  reload(): void {
    this.#nutritionistService.listPatientAiHistory(this.patientId()).subscribe({
      next: entries => {
        this.entries.set(entries);
        this.loading.set(false);
        this.#markSeen();
      },
      error: () => {
        this.#snackbar.open('Erro ao carregar histórico de IA');
        this.loading.set(false);
      },
    });
  }

  #markSeen(): void {
    this.#nutritionistService.markAiHistorySeen(this.patientId()).subscribe({
      next: () => this.seen.emit(),
      error: () => {
        // Sem aviso: o badge continua e a próxima abertura tenta de novo.
      },
    });
  }
}
