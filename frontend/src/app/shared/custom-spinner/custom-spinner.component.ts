import { Component, input, computed } from '@angular/core';
import { CommonModule } from '@angular/common';

@Component({
  selector: 'app-custom-spinner',
  standalone: true,
  imports: [CommonModule],
  templateUrl: './custom-spinner.component.html',
  styleUrls: ['./custom-spinner.component.scss']
})
export class CustomSpinnerComponent {
  value = input<number>(0);
  max = input<number>(100);
  size = input<number>(150);
  strokeWidth = input<number>(10);
  trackColor = input<string>('#e0e0e0');
  progressColor = input<string>('var(--mat-sys-primary)');
  // Vermelho fixo, como o do user-day: --mat-sys-error vira um rosa claro no
  // tema escuro e o excesso deixaria de chamar atenção.
  overflowColor = input<string>('#e53935');

  label = computed(() =>
    `${this.formatNumber(this.value())} kcal`
  );

  subtitle = computed(() =>
    `de ${this.formatNumber(this.max())} kcal`
  );

  percentage = computed(() =>
    this.max() > 0 ? Math.min((this.value() / this.max()) * 100, 100) : 0
  );

  // O que passou da meta vira uma segunda volta, partindo do topo como o
  // progresso. Para em 100%: a partir do dobro da meta o anel fica todo vermelho.
  overflowPercentage = computed(() => {
    const max = this.max();
    const value = this.value();
    return max > 0 && value > max ? Math.min(((value - max) / max) * 100, 100) : 0;
  });

  radius = computed(() =>
    (this.size() - this.strokeWidth()) / 2
  );

  circumference = computed(() =>
    2 * Math.PI * this.radius()
  );

  strokeDashoffset = computed(() =>
    this.#dashoffset(this.percentage())
  );

  overflowDashoffset = computed(() =>
    this.#dashoffset(this.overflowPercentage())
  );

  viewBox = computed(() =>
    `0 0 ${this.size()} ${this.size()}`
  );

  center = computed(() =>
    this.size() / 2
  );

  #dashoffset(percentage: number): number {
    return this.circumference() - (percentage / 100) * this.circumference();
  }

  private formatNumber(value: number): string {
    return new Intl.NumberFormat('pt-BR').format(value);
  }
}
