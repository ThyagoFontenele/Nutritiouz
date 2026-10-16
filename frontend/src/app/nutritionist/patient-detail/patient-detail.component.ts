import { Component, computed, DestroyRef, inject, OnInit, signal, viewChild } from '@angular/core';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';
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
import { chatStream } from '../../shared/chat/chat-stream';
import { NotificationPillComponent } from '../notification-pill/notification-pill.component';
import { emptyPatientNotifications, PatientNotifications } from '../patient-notifications';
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
    NotificationPillComponent,
  ],
})
export class PatientDetailComponent implements OnInit {
  readonly #route = inject(ActivatedRoute);
  readonly #router = inject(Router);
  readonly #nutritionistService = inject(NutritionistService);
  readonly #snackbar = inject(SnackbarService);
  readonly #destroyRef = inject(DestroyRef);

  patient = signal<User | null>(null);
  /**
   * Metas do nutricionista, editadas na aba Refeições. Cada salvamento manda o
   * objeto inteiro, então ele precisa estar carregado antes de a aba abrir.
   */
  goals = signal<NutritionGoals | null>(null);
  loading = signal(true);
  /** Novidades do paciente: badge do botão de chat e da aba Histórico de IA. */
  notifications = signal<PatientNotifications>(emptyPatientNotifications(0));
  chatUnread = computed(() => this.notifications().unreadChat);
  newAiHistory = computed(() => this.notifications().newAiHistory);

  /**
   * Só existe enquanto a aba Histórico de IA está aberta: o conteúdo é
   * `matTabContent`, criado ao abrir a aba e descartado ao sair dela.
   */
  private readonly aiHistoryTab = viewChild(AiHistoryTabComponent);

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

  /** A aba Histórico de IA mostrou a lista e marcou como visto. */
  onAiHistorySeen(): void {
    this.notifications.update(current => ({ ...current, newAiHistory: 0 }));
  }

  #loadNotifications(patientId: number): void {
    this.#nutritionistService.getPatientNotifications(patientId).subscribe({
      next: notifications => {
        this.notifications.set(notifications);
        // Com a aba aberta, interação nova entra na lista na hora, e a própria
        // aba marca como vista.
        if (notifications.newAiHistory > 0) {
          this.aiHistoryTab()?.reload();
        }
      },
      error: () => {
        // Mantém os últimos contadores; o próximo aviso tenta de novo.
      },
    });
  }

  ngOnInit(): void {
    const id = Number(this.#route.snapshot.paramMap.get('id'));
    if (!id) return;

    // Fora do forkJoin: os badges são acessórios e não podem travar a tela. O
    // stream recarrega a cada abertura (inclusive reconexões) e a cada aviso de
    // que algum paciente usou a IA ou escreveu.
    this.#loadNotifications(id);
    chatStream(this.#nutritionistService.notificationsStreamUrl)
      .pipe(takeUntilDestroyed(this.#destroyRef))
      .subscribe(() => this.#loadNotifications(id));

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
