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

  label = computed(() => 
    `${this.formatNumber(this.value())} kcal`
  );

  subtitle = computed(() => 
    `de ${this.formatNumber(this.max())} kcal`
  );

  percentage = computed(() => 
    Math.min((this.value() / this.max()) * 100, 100)
  );

  radius = computed(() => 
    (this.size() - this.strokeWidth()) / 2
  );

  circumference = computed(() => 
    2 * Math.PI * this.radius()
  );

  strokeDashoffset = computed(() => 
    this.circumference() - (this.percentage() / 100) * this.circumference()
  );

  viewBox = computed(() => 
    `0 0 ${this.size()} ${this.size()}`
  );

  center = computed(() => 
    this.size() / 2
  );

  private formatNumber(value: number): string {
    return new Intl.NumberFormat('pt-BR').format(value);
  }
}