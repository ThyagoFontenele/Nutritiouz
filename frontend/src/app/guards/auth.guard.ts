import { inject } from "@angular/core";
import { CanActivateFn, Router } from "@angular/router";
import { createAppGuard } from "./create-app-guard";

export const authGuard: CanActivateFn = (route, state) => {
  const router = inject(Router);

  return createAppGuard(([app]) => {
    if (app.isNutritionist) {
      return router.createUrlTree(['/nutritionist/patients']);
    }

    if (app.user) {
      return true;
    }

    return router.createUrlTree(['/auth/login']);
  })(route, state);
};
