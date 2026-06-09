import { Component, inject, input, OnInit, signal } from '@angular/core';
import { DatePipe } from '@angular/common';
import { MatCardModule } from '@angular/material/card';
import { MatChipsModule } from '@angular/material/chips';
import { MatIconModule } from '@angular/material/icon';
import { MatProgressSpinnerModule } from '@angular/material/progress-spinner';

import { NutritionistService } from '../../nutritionist.service';
import { SnackbarService } from '../../../shared/snackbar.service';
import { AiFoodCardComponent } from '../../../shared/ai-food-card/ai-food-card.component';
import {
  AiHistoryEntry,
  AiHistoryType,
  CalorieEquivRequest,
  ReplaceRequest,
  SuggestionRequest,
} from './ai-history.model';

interface AiTypeMeta {
  label: string;
  icon: string;
}

@Component({
  selector: 'app-ai-history-tab',
  templateUrl: './ai-history-tab.component.html',
  styleUrl: './ai-history-tab.component.scss',
  imports: [
    DatePipe,
    MatCardModule,
    MatChipsModule,
    MatIconModule,
    MatProgressSpinnerModule,
    AiFoodCardComponent,
  ],
})
export class AiHistoryTabComponent implements OnInit {
  readonly #nutritionistService = inject(NutritionistService);
  readonly #snackbar = inject(SnackbarService);

  patientId = input.required<number>();
  entries = signal<AiHistoryEntry[]>([]);
  loading = signal(true);

  // Exposed so the template can switch on the type.
  readonly AiHistoryType = AiHistoryType;

  readonly #typeMeta: Record<AiHistoryType, AiTypeMeta> = {
    [AiHistoryType.FoodSuggestion]: { label: 'Sugestão de alimento', icon: 'lightbulb' },
    [AiHistoryType.FoodReplace]: { label: 'Substituição de alimento', icon: 'swap_horiz' },
    [AiHistoryType.FoodCalorieEquiv]: { label: 'Equivalência calórica', icon: 'sync_alt' },
  };

  ngOnInit(): void {
    this.#nutritionistService.listPatientAiHistory(this.patientId()).subscribe({
      next: entries => {
        this.entries.set(entries);
        this.loading.set(false);
      },
      error: () => {
        this.#snackbar.open('Erro ao carregar histórico de IA');
        this.loading.set(false);
      },
    });
  }

  typeMeta(type: AiHistoryType): AiTypeMeta {
    return this.#typeMeta[type] ?? { label: 'Consulta de IA', icon: 'auto_awesome' };
  }

  asSuggestion(entry: AiHistoryEntry): SuggestionRequest {
    return entry.request as SuggestionRequest;
  }

  asReplace(entry: AiHistoryEntry): ReplaceRequest {
    return entry.request as ReplaceRequest;
  }

  asCalorieEquiv(entry: AiHistoryEntry): CalorieEquivRequest {
    return entry.request as CalorieEquivRequest;
  }
}
