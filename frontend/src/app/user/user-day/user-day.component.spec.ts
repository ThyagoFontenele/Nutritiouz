import { provideHttpClient } from '@angular/common/http';
import { provideHttpClientTesting } from '@angular/common/http/testing';
import { ComponentFixture, TestBed } from '@angular/core/testing';
import { provideNativeDateAdapter } from '@angular/material/core';
import { provideRouter } from '@angular/router';

import { AppContext } from '../../app-context';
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
});
