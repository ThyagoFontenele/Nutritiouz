import { CommonModule } from '@angular/common';
import { Component, computed, input } from '@angular/core';

export type NutrientType = 'protein' | 'carbs' | 'fats';

@Component({
  selector: 'app-nutrient-item',
  imports: [CommonModule],
  templateUrl: './nutrient-item.component.html',
  styleUrl: './nutrient-item.component.scss'
})
export class NutrientItemComponent {
  type = input.required<NutrientType>();
  value = input.required<number>();
  /** Meta diária em gramas definida pelo nutricionista; `null` esconde a meta. */
  goal = input<number | null>(null);

  readonly label = computed(() => {
    switch (this.type()) {
      case 'protein':
        return 'Proteínas';
      case 'carbs':
        return 'Carboidratos';
      case 'fats':
      default:
        return 'Gorduras';
    }
  });

  readonly badgeClass = computed(() => {
    switch (this.type()) {
      case 'protein':
        return 'badge-protein';
      case 'carbs':
        return 'badge-carbs';
      case 'fats':
      default:
        return 'badge-fats';
    }
  });
}
