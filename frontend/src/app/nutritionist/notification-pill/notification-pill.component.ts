import { Component, computed, input } from '@angular/core';
import { MatIconModule } from '@angular/material/icon';

/**
 * Contador de novidades: um ícone opcional e o número, numa pílula vermelha.
 * Não aparece com zero. O texto completo fica em `label`, lido por leitor de
 * tela e mostrado no tooltip nativo.
 */
@Component({
  selector: 'app-notification-pill',
  imports: [MatIconModule],
  template: `
    @if (count() > 0) {
      <span class="pill" role="status" [attr.aria-label]="label()" [title]="label()">
        @if (icon()) {
          <mat-icon aria-hidden="true">{{ icon() }}</mat-icon>
        }
        <span aria-hidden="true">{{ text() }}</span>
      </span>
    }
  `,
  styles: `
    :host {
      display: inline-flex;
    }

    .pill {
      display: inline-flex;
      align-items: center;
      gap: 2px;
      min-width: 20px;
      height: 20px;
      padding: 0 6px;
      border-radius: 999px;
      // Mesmo vermelho do ponto de não lido do paciente: o --mat-sys-error do
      // tema escuro é um rosa claro que não chama atenção como notificação.
      background-color: #e53935;
      color: #fff;
      font-size: 0.75rem;
      font-weight: 600;
      line-height: 1;
      justify-content: center;
      white-space: nowrap;
    }

    mat-icon {
      font-size: 14px;
      width: 14px;
      height: 14px;
    }
  `,
})
export class NotificationPillComponent {
  readonly count = input.required<number>();
  readonly label = input.required<string>();
  readonly icon = input<string | null>(null);

  readonly text = computed(() => (this.count() > 99 ? '99+' : String(this.count())));
}
