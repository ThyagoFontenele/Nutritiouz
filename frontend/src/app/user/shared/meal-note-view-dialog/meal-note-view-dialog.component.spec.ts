import { ComponentFixture, TestBed } from '@angular/core/testing';
import { MAT_DIALOG_DATA, MatDialogRef } from '@angular/material/dialog';

import { MealNoteViewDialogComponent, MealNoteViewDialogData } from './meal-note-view-dialog.component';

describe('MealNoteViewDialogComponent', () => {
  let fixture: ComponentFixture<MealNoteViewDialogComponent>;

  beforeEach(async () => {
    const data: MealNoteViewDialogData = {
      mealLabel: 'Almoço',
      notes: '100g de proteína;\n60g de arroz ou macarrão;\n<b>50g</b> de feijão',
    };

    await TestBed.configureTestingModule({
      imports: [MealNoteViewDialogComponent],
      providers: [
        { provide: MAT_DIALOG_DATA, useValue: data },
        { provide: MatDialogRef, useValue: { close: jasmine.createSpy('close') } },
      ],
    }).compileComponents();

    fixture = TestBed.createComponent(MealNoteViewDialogComponent);
    fixture.detectChanges();
  });

  it('mostra a refeição no título e o texto como foi escrito', () => {
    const element = fixture.nativeElement as HTMLElement;

    expect(element.querySelector('[mat-dialog-title]')!.textContent!.trim()).toBe('Anotações do Almoço');
    // Texto puro: as quebras de linha ficam e nada vira HTML.
    const notes = element.querySelector('.notes')!;
    expect(notes.textContent).toBe('100g de proteína;\n60g de arroz ou macarrão;\n<b>50g</b> de feijão');
    expect(notes.querySelector('b')).toBeNull();
  });
});
