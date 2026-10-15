import { Component, inject, OnInit, signal } from '@angular/core';
import { ActivatedRoute, Router, RouterLink } from '@angular/router';
import { MatBadgeModule } from '@angular/material/badge';
import { MatButtonModule } from '@angular/material/button';
import { MatIconModule } from '@angular/material/icon';
import { MatProgressSpinnerModule } from '@angular/material/progress-spinner';
import { MatTabsModule } from '@angular/material/tabs';
import { forkJoin } from 'rxjs';

import { NutritionistService } from '../nutritionist.service';
import { NutritiouzToolbarComponent } from '../../shared/nutritiouz-toolbar/nutritiouz-toolbar.component';
import { PersonalDataCardComponent } from '../../shared/personal-data-card/personal-data-card.component';
import { PatientMealsTabComponent } from './patient-meals-tab/patient-meals-tab.component';
import { AiHistoryTabComponent } from './ai-history-tab/ai-history-tab.component';
import { ConsultationSummaryCardComponent } from '../consultation/consultation-summary-card/consultation-summary-card.component';
import { SnackbarService } from '../../shared/snackbar.service';
import { ChatService } from '../../shared/chat/chat.service';
import { User } from '../../user/user';
import { NutritionGoals } from '../../shared/nutrition-goals';

/** Valor de `?tab=` de cada aba, na ordem do `mat-tab-group`. */
const TABS = ['profile', 'meals', 'ai-history'];

@Component({
  selector: 'app-patient-detail',
  templateUrl: './patient-detail.component.html',
  styleUrl: './patient-detail.component.scss',
  imports: [
    RouterLink,
    MatBadgeModule,
    MatButtonModule,
    MatIconModule,
    MatProgressSpinnerModule,
    MatTabsModule,
    NutritiouzToolbarComponent,
    PersonalDataCardComponent,
    PatientMealsTabComponent,
    AiHistoryTabComponent,
    ConsultationSummaryCardComponent,
  ],
})
export class PatientDetailComponent implements OnInit {
  readonly #route = inject(ActivatedRoute);
  readonly #router = inject(Router);
  readonly #nutritionistService = inject(NutritionistService);
  readonly #snackbar = inject(SnackbarService);
  readonly #chat = inject(ChatService);

  patient = signal<User | null>(null);
  /**
   * Metas do nutricionista, editadas na aba Refeições. Cada salvamento manda o
   * objeto inteiro, então ele precisa estar carregado antes de a aba abrir.
   */
  goals = signal<NutritionGoals | null>(null);
  loading = signal(true);
  /** Mensagens do paciente ainda não lidas, para o badge do botão de chat. */
  chatUnread = signal(0);

  /**
   * Aba aberta, guardada em `?tab=`: quem volta da tela de Alimentos (pela seta
   * ou pelo navegador) cai de novo na aba Refeições, e não em Perfil.
   */
  selectedTab = signal(Math.max(TABS.indexOf(this.#route.snapshot.queryParamMap.get('tab') ?? ''), 0));

  onTabChange(index: number): void {
    this.selectedTab.set(index);
    this.#router.navigate([], {
      relativeTo: this.#route,
      queryParams: { tab: index === 0 ? null : TABS[index] },
      replaceUrl: true,
    });
  }

  ngOnInit(): void {
    const id = Number(this.#route.snapshot.paramMap.get('id'));
    if (!id) return;

    // Fora do forkJoin: o badge é acessório e não pode travar a tela se falhar.
    this.#chat.unread(this.#chat.nutritionistBase(id)).subscribe({
      next: status => this.chatUnread.set(status.unreadCount),
      error: () => this.chatUnread.set(0),
    });

    // As metas vêm junto: salvar sem tê-las carregado apagaria as existentes.
    forkJoin({
      patient: this.#nutritionistService.getPatient(id),
      goals: this.#nutritionistService.getPatientGoals(id),
    }).subscribe({
      next: ({ patient, goals }) => {
        this.patient.set(patient);
        this.goals.set(goals);
        this.loading.set(false);
      },
      error: () => {
        this.#snackbar.open('Erro ao carregar dados do paciente');
        this.loading.set(false);
      },
    });
  }
}
