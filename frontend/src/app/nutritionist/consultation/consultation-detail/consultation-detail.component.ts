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
import { UnsavedChangesAware } from '../../../guards/unsaved-changes.guard';
import { Consultation, ConsultationStatus, ConsultationUpsertPayload } from '../consultation.model';

@Component({
  selector: 'app-consultation-detail',
  templateUrl: './consultation-detail.component.html',
  styleUrl: './consultation-detail.component.scss',
  host: {
    '(window:beforeunload)': 'onBeforeUnload($event)',
  },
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
export class ConsultationDetailComponent implements OnInit, UnsavedChangesAware {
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
    // Trava de reentrância: o botão já fica desabilitado durante a requisição,
    // mas sem isso um duplo clique rápido dispara dois POSTs.
    if (this.saving() || this.finalizing()) return;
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
          // A tela deixa de ser "nova" assim que a consulta existe: se a saída
          // demorar ou for cancelada, o próximo salvar edita esta consulta em
          // vez de criar outra.
          this.isNew.set(false);
          this.consultation.set(created);
          // Sem isso o `unsavedChangesGuard` barra a própria saída pós-criação.
          this.form.markAsPristine();
          this.#snackbar.open('Consulta criada');
          // Volta para o histórico. `replaceUrl` tira o `/new` da pilha: voltar
          // no navegador não retorna para o formulário já enviado.
          this.#router.navigate(['/nutritionist/patients', this.patientId(), 'consultations'], {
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
        this.form.markAsPristine();
        this.#snackbar.open('Consulta salva');
      },
      error: () => {
        this.saving.set(false);
        this.#snackbar.open('Erro ao salvar a consulta');
      },
    });
  }

  finalize(): void {
    if (this.saving() || this.finalizing()) return;
    if (this.form.invalid) {
      this.form.markAllAsTouched();
      return;
    }
    const id = this.consultation()?.id;
    if (!id) return;

    this.finalizing.set(true);
    // Sem duração: fica aberta até a resposta, que troca pela mensagem final.
    this.#snackbar.open('Salvando...', undefined, { duration: undefined });
    this.#nutritionistService.finalizeConsultation(this.patientId(), id, this.#buildPayload()).subscribe({
      next: finalized => {
        this.consultation.set(finalized);
        this.finalizing.set(false);
        this.form.markAsPristine();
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

  /**
   * Contrato do `unsavedChangesGuard`. Consulta finalizada é somente leitura,
   * então o rascunho só existe enquanto o formulário está editável.
   */
  hasUnsavedChanges(): boolean {
    return !this.isFinished() && this.form.dirty;
  }

  /**
   * Recarregar a página ou fechar a aba não passa pelo router — só o
   * `beforeunload` nativo segura. O texto do aviso é escolhido pelo navegador.
   */
  onBeforeUnload(event: Event): void {
    if (!this.hasUnsavedChanges()) return;
    event.preventDefault();
    // Navegadores antigos ignoram o `preventDefault` e só olham o returnValue.
    event.returnValue = true;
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
