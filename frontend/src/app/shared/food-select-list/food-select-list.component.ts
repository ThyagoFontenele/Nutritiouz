import { Component, input, output } from '@angular/core';
import { MatButtonModule } from '@angular/material/button';
import { MatFormFieldModule } from '@angular/material/form-field';
import { MatIconModule } from '@angular/material/icon';
import { MatInputModule } from '@angular/material/input';

import { Food } from '../food';

/** Uma linha da lista: o alimento com id garantido. */
export interface FoodSelectOption {
  id: number;
  food: Food;
  /** Texto curto depois do peso e das kcal, como "na refeição". */
  hint?: string;
}

export interface FoodQuantityChange {
  id: number;
  delta: number;
}

/** Chave de busca do nome: sem acento e em minúsculas. */
export function foodSearchKey(value: string): string {
  return value
    .normalize('NFD')
    .replace(/\p{Diacritic}/gu, '')
    .toLowerCase();
}

/**
 * Lista de alimentos com busca e caixa de marcar, a mesma tela da seleção em
 * lote do paciente e da escolha de substituições do nutricionista. Só
 * apresenta: quem usa guarda a busca, filtra os itens e guarda a seleção. Com
 * `quantities`, a linha marcada ganha os botões de - e +; sem, é só marcar.
 */
@Component({
  selector: 'app-food-select-list',
  imports: [MatFormFieldModule, MatInputModule, MatButtonModule, MatIconModule],
  templateUrl: './food-select-list.component.html',
  styleUrl: './food-select-list.component.scss',
})
export class FoodSelectListComponent {
  /** Itens já filtrados pela busca, na ordem de exibição. */
  readonly items = input.required<FoodSelectOption[]>();
  readonly search = input('');
  readonly selected = input.required<ReadonlySet<number>>();
  /** Quantidade de cada marcado; `null` esconde os botões de - e +. */
  readonly quantities = input<ReadonlyMap<number, number> | null>(null);
  readonly minQuantity = input(1);
  readonly maxQuantity = input(99);

  readonly searchChange = output<string>();
  readonly toggled = output<number>();
  readonly quantityChanged = output<FoodQuantityChange>();

  isSelected(id: number): boolean {
    return this.selected().has(id);
  }

  quantityOf(id: number): number {
    return this.quantities()?.get(id) ?? this.minQuantity();
  }

  onSearch(event: Event): void {
    this.searchChange.emit((event.target as HTMLInputElement).value);
  }
}
