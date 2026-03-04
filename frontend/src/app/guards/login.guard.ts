import { inject } from '@angular/core';
import { CanActivateFn, Router } from '@angular/router';
import { createAppGuard } from './create-app-guard';

export const loginGuard: CanActivateFn = (route, state) => {
  const router = inject(Router);

  return createAppGuard(([app]) => {
    if (app.user) {
      return router.createUrlTree(['']);
    }

    return true;
  })(route, state);
};
