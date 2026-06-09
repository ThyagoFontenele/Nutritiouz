import { Component, inject, OnInit, signal } from '@angular/core';
import { DatePipe } from '@angular/common';
import { ActivatedRoute, Router } from '@angular/router';
import { MatButtonModule } from '@angular/material/button';
import { MatCardModule } from '@angular/material/card';
import { MatChipsModule } from '@angular/material/chips';
import { MatIconModule } from '@angular/material/icon';
import { MatProgressSpinnerModule } from '@angular/material/progress-spinner';

import { NutritionistService } from '../../nutritionist.service';
import { SnackbarService } from '../../../shared/snackbar.service';
import { NutritiouzToolbarComponent } from '../../../shared/nutritiouz-toolbar/nutritiouz-toolbar.component';
import { ConsultationListItem, ConsultationStatus } from '../consultation.model';

@Component({
  selector: 'app-consultation-history',
  templateUrl: './consultation-history.component.html',
  styleUrl: './consultation-history.component.scss',
  imports: [
    DatePipe,
    MatButtonModule,
    MatCardModule,
    MatChipsModule,
    MatIconModule,
    MatProgressSpinnerModule,
    NutritiouzToolbarComponent,
  ],
})
export class ConsultationHistoryComponent implements OnInit {
  readonly #route = inject(ActivatedRoute);
  readonly #router = inject(Router);
  readonly #nutritionistService = inject(NutritionistService);
  readonly #snackbar = inject(SnackbarService);

  readonly ConsultationStatus = ConsultationStatus;

  patientId = signal<number>(0);
  consultations = signal<ConsultationListItem[]>([]);
  loading = signal(true);

  ngOnInit(): void {
    const id = Number(this.#route.snapshot.paramMap.get('id'));
    if (!id) return;
    this.patientId.set(id);

    this.#nutritionistService.listConsultations(id).subscribe({
      next: consultations => {
        this.consultations.set(consultations);
        this.loading.set(false);
      },
      error: () => {
        this.#snackbar.open('Erro ao carregar as consultas');
        this.loading.set(false);
      },
    });
  }

  openConsultation(consultationId: number): void {
    this.#router.navigate(['/nutritionist/patients', this.patientId(), 'consultations', consultationId]);
  }

  newConsultation(): void {
    this.#router.navigate(['/nutritionist/patients', this.patientId(), 'consultations', 'new']);
  }
}
