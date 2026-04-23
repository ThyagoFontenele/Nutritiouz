import { Component, inject } from '@angular/core';
import { MatBottomSheetRef } from '@angular/material/bottom-sheet';
import { MatListModule } from '@angular/material/list';
import { MatIconModule } from '@angular/material/icon';

export type AiBottomSheetAction = 'suggest' | 'replace' | 'calorie-equiv';

@Component({
  selector: 'app-bottom-sheet-ai-functions',
  imports: [MatListModule, MatIconModule],
  templateUrl: './bottom-sheet-ai-functions.component.html',
  styleUrl: './bottom-sheet-ai-functions.component.scss',
})
export class BottomSheetAiFunctionsComponent {
  #bottomSheetRef =
    inject<MatBottomSheetRef<BottomSheetAiFunctionsComponent>>(MatBottomSheetRef);

  selectAction(action: AiBottomSheetAction, event: MouseEvent): void {
    event.preventDefault();
    this.#bottomSheetRef.dismiss(action);
  }
}
