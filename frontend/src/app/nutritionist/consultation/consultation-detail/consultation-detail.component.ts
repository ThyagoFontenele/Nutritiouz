import { Component, computed, inject, OnInit, signal } from '@angular/core';
import { DatePipe } from '@angular/common';
import { FormControl, FormGroup, ReactiveFormsModule, Validators } from '@angular/forms';
import { ActivatedRoute, Router } from '@angular/router';
import { MatButtonModule } from '@angular/material/button';
import { MatCardModule } from '@angular/material/card';
import { MatDatepickerModule } from '@angular/material/datepicker';
import { MatFormFieldModule } from '@angular/material/form-field';
import { MatIconModule } from '@angular/material/icon';
import { MatInputModule } from '@angular/material/input';
import { MatProgressSpinnerModule } from '@angular/material/progress-spinner';

import { NutritionistService } from '../../nutritionist.service';
import { SnackbarService } from '../../../shared/snackbar.service';
import { NutritiouzToolbarComponent } from '../../../shared/nutritiouz-toolbar/nutritiouz-toolbar.component';
import { Consultation, ConsultationStatus, ConsultationUpsertPayload } from '../consultation.model';

@Component({
  selector: 'app-consultation-detail',
  templateUrl: './consultation-detail.component.html',
  styleUrl: './consultation-detail.component.scss',
  imports: [
    DatePipe,
    ReactiveFormsModule,
    MatButtonModule,
    MatCardModule,
    MatDatepickerModule,
    MatFormFieldModule,
    MatIconModule,
    MatInputModule,
    MatProgressSpinnerModule,
    NutritiouzToolbarComponent,
  ],
})
export class ConsultationDetailComponent implements OnInit {
  readonly #route = inject(ActivatedRoute);
  readonly #router = inject(Router);
  readonly #nutritionistService = inject(NutritionistService);
  readonly #snackbar = inject(SnackbarService);

  patientId = signal<number>(0);
  consultation = signal<Consultation | null>(null);
  loading = signal(true);
  saving = signal(false);
  finalizing = signal(false);
  isNew = signal(false);

  readonly isFinished = computed(() => this.consultation()?.status === ConsultationStatus.Finished);

  readonly form = new FormGroup({
    title: new FormControl<string>('', { nonNullable: true, validators: [Validators.required] }),
    notes: new FormControl<string>('', { nonNullable: true }),
    observations: new FormControl<string>('', { nonNullable: true }),
    nextSteps: new FormControl<string>('', { nonNullable: true }),
    weight: new FormControl<number | null>(null),
    measurements: new FormControl<string>('', { nonNullable: true }),
    consultationDate: new FormControl<Date>(new Date(), { nonNullable: true, validators: [Validators.required] }),
  });

  ngOnInit(): void {
    const patientId = Number(this.#route.snapshot.paramMap.get('id'));
    const consultationParam = this.#route.snapshot.paramMap.get('consultationId');
    if (!patientId || !consultationParam) return;
    this.patientId.set(patientId);

    if (consultationParam === 'new') {
      this.isNew.set(true);
      this.loading.set(false);
      return;
    }

    this.#nutritionistService.getConsultation(patientId, Number(consultationParam)).subscribe({
      next: consultation => {
        this.consultation.set(consultation);
        this.#patchForm(consultation);
        this.loading.set(false);
      },
      error: () => {
        this.#snackbar.open('Erro ao carregar a consulta');
        this.loading.set(false);
      },
    });
  }

  save(): void {
    if (this.form.invalid) {
      this.form.markAllAsTouched();
      return;
    }
    this.saving.set(true);
    const payload = this.#buildPayload();

    if (this.isNew()) {
      this.#nutritionistService.createConsultation(this.patientId(), payload).subscribe({
        next: created => {
          this.saving.set(false);
          this.#snackbar.open('Consulta criada');
          this.#router.navigate(['/nutritionist/patients', this.patientId(), 'consultations', created.id], {
            replaceUrl: true,
          });
        },
        error: () => {
          this.saving.set(false);
          this.#snackbar.open('Erro ao criar a consulta');
        },
      });
      return;
    }

    this.#nutritionistService.updateConsultation(this.patientId(), this.consultation()!.id, payload).subscribe({
      next: updated => {
        this.consultation.set(updated);
        this.saving.set(false);
        this.#snackbar.open('Consulta salva');
      },
      error: () => {
        this.saving.set(false);
        this.#snackbar.open('Erro ao salvar a consulta');
      },
    });
  }

  finalize(): void {
    if (this.form.invalid) {
      this.form.markAllAsTouched();
      return;
    }
    const id = this.consultation()?.id;
    if (!id) return;

    this.finalizing.set(true);
    this.#nutritionistService.finalizeConsultation(this.patientId(), id, this.#buildPayload()).subscribe({
      next: finalized => {
        this.consultation.set(finalized);
        this.finalizing.set(false);
        if (finalized.aiSummary) {
          this.#snackbar.open('Consulta finalizada');
        } else {
          this.#snackbar.open('Consulta finalizada, mas o resumo de IA não pôde ser gerado');
        }
      },
      error: () => {
        this.finalizing.set(false);
        this.#snackbar.open('Erro ao finalizar a consulta');
      },
    });
  }

  #patchForm(consultation: Consultation): void {
    this.form.patchValue({
      title: consultation.title,
      notes: consultation.notes,
      observations: consultation.observations,
      nextSteps: consultation.nextSteps,
      weight: consultation.weight || null,
      measurements: consultation.measurements,
      consultationDate: new Date(consultation.consultationDate),
    });
  }

  #buildPayload(): ConsultationUpsertPayload {
    const value = this.form.getRawValue();
    return {
      title: value.title,
      notes: value.notes,
      observations: value.observations,
      nextSteps: value.nextSteps,
      weight: value.weight ?? 0,
      measurements: value.measurements,
      consultationDate: value.consultationDate.toISOString(),
    };
  }
}
