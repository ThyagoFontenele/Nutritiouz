import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { ComponentFixture, TestBed } from '@angular/core/testing';
import { provideNativeDateAdapter } from '@angular/material/core';
import { MatDialog } from '@angular/material/dialog';
import { provideRouter } from '@angular/router';

import { environment } from '../../../environments/environment';
import { AppContext } from '../../app-context';
import { MealType } from '../../shared/meal-type';
import { EMPTY_NUTRITION_GOALS } from '../../shared/nutrition-goals';
import { MealNoteViewDialogComponent } from '../shared/meal-note-view-dialog/meal-note-view-dialog.component';
import { User } from '../user';
import { UserDayComponent } from './user-day.component';

describe('UserDayComponent', () => {
  let component: UserDayComponent;
  let fixture: ComponentFixture<UserDayComponent>;

  beforeEach(async () => {
    await TestBed.configureTestingModule({
      imports: [UserDayComponent],
      providers: [
        provideHttpClient(),
        provideHttpClientTesting(),
        provideNativeDateAdapter(),
        provideRouter([]),
      ],
    })
    .compileComponents();

    // Sem sessão o componente nem constrói: lê a meta calórica do usuário.
    const app = TestBed.inject(AppContext);
    app.today = new Date('2026-09-27T12:00:00Z');
    app.user = { caloriesBurned: 2000 } as User;

    fixture = TestBed.createComponent(UserDayComponent);
    component = fixture.componentInstance;
    fixture.detectChanges();
  });

  function mainFab(): HTMLButtonElement {
    return fixture.nativeElement.querySelector('.fab-main');
  }

  function menuItems(): HTMLButtonElement[] {
    return Array.from(fixture.nativeElement.querySelectorAll('.fab-menu-items button'));
  }

  function menuItem(label: string): HTMLButtonElement {
    const item = menuItems().find(button => button.textContent?.includes(label));
    if (!item) throw new Error(`Item "${label}" não encontrado no menu de IA`);
    return item;
  }

  it('should create', () => {
    expect(component).toBeTruthy();
  });

  it('não tem mais o botão de IA na toolbar', () => {
    expect(fixture.nativeElement.querySelector('#ai-button')).toBeNull();
  });

  it('abre e fecha o menu de IA pelo FAB principal', () => {
    expect(mainFab().getAttribute('aria-expanded')).toBe('false');

    mainFab().click();
    fixture.detectChanges();

    expect(mainFab().getAttribute('aria-expanded')).toBe('true');
    expect(fixture.nativeElement.querySelector('.fab-menu.open')).not.toBeNull();

    mainFab().click();
    fixture.detectChanges();

    expect(mainFab().getAttribute('aria-expanded')).toBe('false');
  });

  it('mostra foto, texto e as três ações de IA numa data editável', () => {
    expect(menuItems().map(button => button.textContent?.trim())).toEqual([
      'photo_camera Registrar por foto',
      'edit_note Descrever refeição',
      'calculate Equivalência calórica',
      'restaurant Melhor escolha',
      'question_exchange Substituir um alimento',
    ]);
  });

  it('esconde o registro por foto e por texto fora da janela de edição', () => {
    component.onDateChange('2026-09-01');
    fixture.detectChanges();

    expect(menuItems().map(button => button.textContent?.trim())).toEqual([
      'calculate Equivalência calórica',
      'restaurant Melhor escolha',
      'question_exchange Substituir um alimento',
    ]);
  });

  it('fecha o menu e abre a ação escolhida', () => {
    const openReplace = spyOn(component, 'openReplaceFoodDialog');
    mainFab().click();
    fixture.detectChanges();

    menuItem('Substituir um alimento').click();
    fixture.detectChanges();

    expect(openReplace).toHaveBeenCalled();
    expect(component.isAiMenuOpen()).toBeFalse();
  });

  it('fecha o menu ao tocar fora ou apertar Esc', () => {
    mainFab().click();
    fixture.detectChanges();

    (fixture.nativeElement.querySelector('.fab-scrim') as HTMLElement).click();
    fixture.detectChanges();
    expect(component.isAiMenuOpen()).toBeFalse();

    mainFab().click();
    fixture.detectChanges();

    document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape' }));
    fixture.detectChanges();
    expect(component.isAiMenuOpen()).toBeFalse();
  });

  describe('anotações do nutricionista', () => {
    const lunchNotes = '100g de proteína;\n60g de arroz ou macarrão';

    beforeEach(() => {
      // Dia sem nada registrado e sem limites: o card do almoço só existe pela anotação.
      const http = TestBed.inject(HttpTestingController);
      http.expectOne(req => req.url === `${environment.apiBaseUrl}/meal`).flush([]);
      http.expectOne(`${environment.apiBaseUrl}/user/goals`).flush(EMPTY_NUTRITION_GOALS);
      http.expectOne(`${environment.apiBaseUrl}/user/meal-notes`).flush([{ mealType: MealType.Lunch, notes: lunchNotes }]);
      fixture.detectChanges();
    });

    function noteButtons(): HTMLButtonElement[] {
      return Array.from(fixture.nativeElement.querySelectorAll('app-meal-card .note-button'));
    }

    it('mostra o card e o ícone só na refeição com anotação', () => {
      expect(component.displayMeals().map(meal => meal.type)).toEqual([MealType.Lunch]);
      expect(noteButtons().length).toBe(1);
    });

    it('mantém o ícone fora da janela de edição', () => {
      component.onDateChange('2026-09-01');
      TestBed.inject(HttpTestingController).expectOne(req => req.url === `${environment.apiBaseUrl}/meal`).flush([]);
      fixture.detectChanges();

      expect(noteButtons().length).toBe(1);
    });

    it('abre a anotação para leitura', () => {
      const open = spyOn(TestBed.inject(MatDialog), 'open');

      noteButtons()[0].click();

      expect(open).toHaveBeenCalledWith(MealNoteViewDialogComponent, jasmine.objectContaining({
        data: { mealLabel: 'Almoço', notes: lunchNotes },
      }));
    });
  });
});
