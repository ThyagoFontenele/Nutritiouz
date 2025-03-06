import { Injectable } from '@angular/core';
import { CanActivate, Router, UrlTree } from '@angular/router';
import { Observable } from 'rxjs';
import { first, map } from 'rxjs/operators';

import { AppContext } from '../shared/app-context';

@Injectable({
  providedIn: 'root',
})
export class AuthGuard implements CanActivate {
  constructor(private readonly router: Router,
              private readonly app: AppContext) {

  }

  canActivate(): Observable<boolean | UrlTree> {
    return this.app
      .sessionInfo$
      .pipe(
        first(),
        map(() => {
          if (this.app.user) {
            return true;
          }

          return this.router.createUrlTree(['/login'], {
            queryParams: { returnUrl: location.pathname },
          });
        }),
      );
  }
}
