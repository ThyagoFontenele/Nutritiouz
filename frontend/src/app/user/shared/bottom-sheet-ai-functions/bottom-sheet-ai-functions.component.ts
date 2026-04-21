import { Component, inject } from '@angular/core';
import { MatBottomSheetRef } from '@angular/material/bottom-sheet';
import { MatListModule } from '@angular/material/list';

@Component({
  selector: 'app-bottom-sheet-ai-functions',
  imports: [MatListModule],
  templateUrl: './bottom-sheet-ai-functions.component.html',
  styleUrl: './bottom-sheet-ai-functions.component.scss',
})
export class BottomSheetAiFunctionsComponent {
  #bottomSheetRef =
    inject<MatBottomSheetRef<BottomSheetAiFunctionsComponent>>(MatBottomSheetRef);

  openLink(event: MouseEvent): void {
    this.#bottomSheetRef.dismiss();
    event.preventDefault();
  }
}
