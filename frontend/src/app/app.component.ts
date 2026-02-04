import { Component, inject, signal } from '@angular/core';
import { MatButtonModule } from '@angular/material/button';
import { MatProgressSpinnerModule } from '@angular/material/progress-spinner';
import { RouterOutlet } from '@angular/router';

import { SessionInfoService } from './session-info.service';
import { AppContext } from './app-context';
import { NutritiouzToolbarComponent } from './shared/nutritiouz-toolbar/nutritiouz-toolbar.component';

@Component({
  selector: 'app-root',
  imports: [
    RouterOutlet,
    MatButtonModule,
    MatProgressSpinnerModule,
    NutritiouzToolbarComponent
],
  templateUrl: './app.component.html',
  styleUrl: './app.component.scss',
})
export class AppComponent {

  readonly #sessionInfoService = inject(SessionInfoService);
  readonly #app = inject(AppContext);

  bootstrapping = signal(false);
  error = signal(false);
  isAuthenticated = signal(false);

  constructor() {
    this.bootstrap();
  }

  bootstrap(): void {
    this.bootstrapping.set(true);
    this.error.set(false);

    this.#sessionInfoService.get()
      .subscribe({
        next: sessionInfo => {
          if (sessionInfo.user) {
            this.isAuthenticated.set(true);
          } else {
            this.isAuthenticated.set(false);
          }

          this.#app.setSessionInfo(sessionInfo);
          this.bootstrapping.set(false);
        },
        error: () => {
          this.bootstrapping.set(false);
          this.error.set(true);
        },
      });
  }
}
