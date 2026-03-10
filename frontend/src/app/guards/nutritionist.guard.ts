import { inject } from '@angular/core';
import { CanActivateFn, Router } from '@angular/router';
import { createAppGuard } from './create-app-guard';

export const nutritionistGuard: CanActivateFn = (route, state) => {
  const router = inject(Router);

  return createAppGuard(([app]) => {
    if (app.isNutritionist) {
      return true;
    }

    return router.createUrlTree(['/auth/login']);
  })(route, state);
};
