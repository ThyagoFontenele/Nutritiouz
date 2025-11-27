import { inject } from '@angular/core';
import { CanActivateFn, Router, UrlTree } from '@angular/router';
import { Observable } from 'rxjs';
import { first, map } from 'rxjs/operators';

import { AppContext } from '../shared/app-context';

export const loginGuard: CanActivateFn = (): Observable<boolean | UrlTree> => {
  const router = inject(Router);
  const app = inject(AppContext);

  return app
    .sessionInfo$
    .pipe(
      first(),
      map(() => {
        if (localStorage.getItem('authenticated')) {
          return router.createUrlTree(['/home']);
        }

        return true;
      }),
    );
};
