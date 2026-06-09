import { Component, input, output } from '@angular/core';
import { MatCardModule } from '@angular/material/card';

export interface AiFoodCardItem {
  name: string;
  weight?: number;
  calories?: number;
  protein?: number;
  carbs?: number;
  fats?: number;
  reason?: string;
}

@Component({
  selector: 'app-ai-food-card',
  templateUrl: './ai-food-card.component.html',
  styleUrl: './ai-food-card.component.scss',
  imports: [MatCardModule],
})
export class AiFoodCardComponent {
  item = input.required<AiFoodCardItem>();
  clickable = input(false);
  cardSelect = output<AiFoodCardItem>();

  onClick(): void {
    if (this.clickable()) {
      this.cardSelect.emit(this.item());
    }
  }
}
