import { ComponentFixture, TestBed } from '@angular/core/testing';
import { MAT_DIALOG_DATA, MatDialogRef } from '@angular/material/dialog';

import { MEAL_NOTE_MAX_LENGTH } from '../../../shared/meal-note';
import { MealNoteDialogComponent, MealNoteDialogData } from './meal-note-dialog.component';

describe('MealNoteDialogComponent', () => {
  let fixture: ComponentFixture<MealNoteDialogComponent>;
  let component: MealNoteDialogComponent;
  let dialogRef: jasmine.SpyObj<MatDialogRef<MealNoteDialogComponent>>;

  async function setup(data: MealNoteDialogData): Promise<void> {
    dialogRef = jasmine.createSpyObj('MatDialogRef', ['close']);
    await TestBed.configureTestingModule({
      imports: [MealNoteDialogComponent],
      providers: [
        { provide: MAT_DIALOG_DATA, useValue: data },
        { provide: MatDialogRef, useValue: dialogRef },
      ],
    }).compileComponents();

    fixture = TestBed.createComponent(MealNoteDialogComponent);
    component = fixture.componentInstance;
    fixture.detectChanges();
  }

  function button(text: string): HTMLButtonElement | undefined {
    return Array.from((fixture.nativeElement as HTMLElement).querySelectorAll('button'))
      .find(b => b.textContent!.trim() === text);
  }

  it('começa com a anotação atual e oferece remover', async () => {
    await setup({ mealLabel: 'Almoço', notes: '100g de proteína' });

    expect(component.notes.value).toBe('100g de proteína');
    expect(button('Remover anotação')).toBeDefined();
  });

  it('sem anotação não oferece remover nem salvar em branco', async () => {
    await setup({ mealLabel: 'Almoço', notes: null });

    expect(button('Remover anotação')).toBeUndefined();
    expect(button('Salvar')!.disabled).toBeTrue();

    component.notes.setValue('   ');
    fixture.detectChanges();
    expect(button('Salvar')!.disabled).toBeTrue();
  });

  it('salva o texto sem os espaços das pontas, mantendo as quebras de linha', async () => {
    await setup({ mealLabel: 'Almoço', notes: null });

    component.notes.setValue('  100g de proteína;\n60g de arroz  ');
    component.save();

    expect(dialogRef.close).toHaveBeenCalledWith({ notes: '100g de proteína;\n60g de arroz' });
  });

  it('não salva acima do limite', async () => {
    await setup({ mealLabel: 'Almoço', notes: null });

    component.notes.setValue('a'.repeat(MEAL_NOTE_MAX_LENGTH + 1));
    component.save();

    expect(component.canSave()).toBeFalse();
    expect(dialogRef.close).not.toHaveBeenCalled();
  });

  it('remover fecha com texto vazio e cancelar fecha sem valor', async () => {
    await setup({ mealLabel: 'Almoço', notes: '100g de proteína' });

    component.remove();
    expect(dialogRef.close).toHaveBeenCalledWith({ notes: '' });

    component.cancel();
    expect(dialogRef.close).toHaveBeenCalledWith();
  });
});
