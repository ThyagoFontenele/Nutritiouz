import { TestBed } from '@angular/core/testing';
import { MatDialog } from '@angular/material/dialog';
import { ActivatedRouteSnapshot, GuardResult, RouterStateSnapshot } from '@angular/router';
import { Observable, of } from 'rxjs';

import { UnsavedChangesAware, unsavedChangesGuard } from './unsaved-changes.guard';

describe('unsavedChangesGuard', () => {
  const dialog = { open: jasmine.createSpy('open') };

  beforeEach(() => {
    dialog.open.calls.reset();

    TestBed.configureTestingModule({
      providers: [
        { provide: MatDialog, useValue: dialog },
      ],
    });
  });

  function run(hasUnsavedChanges: boolean) {
    const component: UnsavedChangesAware = { hasUnsavedChanges: () => hasUnsavedChanges };

    return TestBed.runInInjectionContext(() => unsavedChangesGuard(
      component,
      {} as ActivatedRouteSnapshot,
      {} as RouterStateSnapshot,
      {} as RouterStateSnapshot));
  }

  function answerDialog(confirmed: boolean): void {
    dialog.open.and.returnValue({ afterClosed: () => of(confirmed) });
  }

  function resultOf(guardResult: unknown): GuardResult | undefined {
    let result: GuardResult | undefined;
    (guardResult as Observable<GuardResult>).subscribe(value => result = value);

    return result;
  }

  it('libera a saída quando não há alterações', () => {
    expect(run(false)).toBeTrue();
    expect(dialog.open).not.toHaveBeenCalled();
  });

  it('libera a saída quando a perda do rascunho é confirmada', () => {
    answerDialog(true);

    expect(resultOf(run(true))).toBeTrue();
    expect(dialog.open).toHaveBeenCalled();
  });

  it('mantém a tela quando a confirmação é cancelada', () => {
    answerDialog(false);

    expect(resultOf(run(true))).toBeFalse();
  });

  it('mantém a tela quando o diálogo é fechado sem resposta', () => {
    dialog.open.and.returnValue({ afterClosed: () => of(undefined) });

    expect(resultOf(run(true))).toBeFalse();
  });
});
