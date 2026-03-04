import { Injectable } from '@angular/core';
import { BehaviorSubject, filter, Observable } from 'rxjs';

import { SessionInfo } from './session-info.model';
import { User } from './user/user';

@Injectable({
  providedIn: 'root',
})
export class AppContext {
  static instance: AppContext;

  private static readonly readySubject = new BehaviorSubject<SessionInfo | null>(null);
  static readonly ready$ = AppContext
    .readySubject
    .pipe(filter(sessionInfo => !!sessionInfo));

  user?: User;
  today!: Date;

  private readonly sessionInfoSubject = new BehaviorSubject<SessionInfo | null>(null);
  sessionInfo$: Observable<SessionInfo> = this.sessionInfoSubject.pipe(filter(sessionInfo => !!sessionInfo));

  constructor() {
    AppContext.instance = this;
  }

  setSessionInfo(sessionInfo: SessionInfo): void {
    this.today = new Date(sessionInfo.today);
    this.setUser(sessionInfo.user);

    AppContext.readySubject.next(sessionInfo);
    this.sessionInfoSubject.next(sessionInfo);
  }

  setUser(user: User): void {
    if (!user) {
      return;
    }

    this.user = user;
  }

  clearSession(): void {
    this.user = undefined;
  }
}
