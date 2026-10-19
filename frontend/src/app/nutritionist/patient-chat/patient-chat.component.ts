import { Component, inject, signal } from '@angular/core';
import { MatIconModule } from '@angular/material/icon';
import { ActivatedRoute } from '@angular/router';

import { NutritiouzToolbarComponent } from '../../shared/nutritiouz-toolbar/nutritiouz-toolbar.component';
import { ChatThreadComponent } from '../../shared/chat/chat-thread/chat-thread.component';
import { injectChatSession } from '../../shared/chat/chat-session';
import { ChatService } from '../../shared/chat/chat.service';
import { ChatSender } from '../../shared/chat/chat.model';
import { NutritionistService } from '../nutritionist.service';

/**
 * Chat do nutricionista com um paciente, aberto pelo botão ao lado do nome no
 * detalhe do paciente. O feedback sobre a IA continua sendo dado na aba
 * Histórico de IA; aqui ele só aparece como parte da conversa.
 */
@Component({
  selector: 'app-patient-chat',
  template: `
    <app-nutritiouz-toolbar [backButton]="true">
      <span toolbarTitle class="chat-title">
        <mat-icon>account_circle</mat-icon>
        <span class="chat-title-name">{{ patientName() ?? 'Paciente' }}</span>
      </span>
    </app-nutritiouz-toolbar>
    <app-chat-thread
      [session]="session"
      emptyText="Escreva para o paciente. O feedback que você deixa no Histórico de IA também aparece aqui."></app-chat-thread>
  `,
  styleUrl: '../../shared/chat/chat-toolbar-title.scss',
  imports: [MatIconModule, NutritiouzToolbarComponent, ChatThreadComponent],
})
export class PatientChatComponent {
  readonly #patientId = Number(inject(ActivatedRoute).snapshot.paramMap.get('id'));

  readonly session = injectChatSession({
    base: inject(ChatService).nutritionistBase(this.#patientId),
    me: ChatSender.Nutritionist,
  });

  readonly patientName = signal<string | null>(null);

  constructor() {
    inject(NutritionistService).getPatient(this.#patientId).subscribe({
      next: patient => this.patientName.set(patient.name ?? null),
      error: () => {
        // A própria conversa já avisa se o paciente não puder ser carregado.
      },
    });
  }
}
