import { Injectable } from '@angular/core';
import { BehaviorSubject, filter, Observable } from 'rxjs';

import { SessionInfo } from '../session-info.model';
import { DateUtils } from './date-utils';
import { User } from './user.model';

@Injectable({
  providedIn: 'root',
})
export class AppContext {
  static instance: AppContext;

  private static readonly readySubject = new BehaviorSubject<SessionInfo>({} as SessionInfo);
  static readonly ready$ = AppContext
    .readySubject
    .pipe(filter(sessionInfo => !!sessionInfo));

  user?: User;
  today?: Date;

  private readonly sessionInfoSubject = new BehaviorSubject<SessionInfo>({} as SessionInfo);
  sessionInfo$: Observable<SessionInfo> = this.sessionInfoSubject.pipe(filter(sessionInfo => !!sessionInfo));

  constructor() {
    AppContext.instance = this;
  }

  setSessionInfo(sessionInfo: SessionInfo): void {
    this.today = DateUtils.getDateFromIsoDate(sessionInfo.today);
    this.setUser(sessionInfo.user);

    AppContext.readySubject.next(sessionInfo);
    this.sessionInfoSubject.next(sessionInfo);

  }

  setUser(user: User): void {
    if (!user) {
      return;
    }

    this.user = new User();
    this.user.name = user.name;
    this.user.email = user.email;
    this.user.height = user.height;
    this.user.weight = user.weight;
    this.user.birthDate = user.birthDate;
  }
}
