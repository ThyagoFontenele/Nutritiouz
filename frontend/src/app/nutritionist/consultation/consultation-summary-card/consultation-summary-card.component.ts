import { Component, inject, input, OnInit, signal } from '@angular/core';
import { DatePipe } from '@angular/common';
import { MatButtonModule } from '@angular/material/button';
import { MatCardModule } from '@angular/material/card';
import { MatIconModule } from '@angular/material/icon';
import { MatProgressSpinnerModule } from '@angular/material/progress-spinner';
import { RouterLink } from '@angular/router';

import { NutritionistService } from '../../nutritionist.service';
import { SnackbarService } from '../../../shared/snackbar.service';
import { ConsultationSummaryCard } from '../consultation.model';

@Component({
  selector: 'app-consultation-summary-card',
  templateUrl: './consultation-summary-card.component.html',
  styleUrl: './consultation-summary-card.component.scss',
  imports: [DatePipe, RouterLink, MatButtonModule, MatCardModule, MatIconModule, MatProgressSpinnerModule],
})
export class ConsultationSummaryCardComponent implements OnInit {
  readonly #nutritionistService = inject(NutritionistService);
  readonly #snackbar = inject(SnackbarService);

  patientId = input.required<number>();
  summary = signal<ConsultationSummaryCard | null>(null);
  loading = signal(true);

  ngOnInit(): void {
    this.#nutritionistService.getLatestConsultationSummary(this.patientId()).subscribe({
      next: summary => {
        this.summary.set(summary);
        this.loading.set(false);
      },
      error: () => {
        this.#snackbar.open('Erro ao carregar o resumo das consultas');
        this.loading.set(false);
      },
    });
  }
}
