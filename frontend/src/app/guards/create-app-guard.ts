import { inject } from '@angular/core';
import { ActivatedRouteSnapshot, GuardResult, RouterStateSnapshot } from '@angular/router';
import { first, map } from 'rxjs/operators';
import { AppContext } from '../app-context';

export const createAppGuard = (callback: (params: [app: AppContext, route: ActivatedRouteSnapshot, state: RouterStateSnapshot]) => GuardResult) =>
  (route: ActivatedRouteSnapshot, state: RouterStateSnapshot) => {
    const app: AppContext = inject(AppContext);

    return app
      .sessionInfo$
      .pipe(
        first(),
        map(() => callback([app, route, state])));
  };
