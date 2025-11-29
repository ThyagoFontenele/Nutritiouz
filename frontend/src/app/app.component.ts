import { AfterViewInit, Component, inject } from '@angular/core';
import { MatButtonModule } from '@angular/material/button';
import { MatProgressSpinnerModule } from '@angular/material/progress-spinner';
import { RouterOutlet } from '@angular/router';

import { SessionInfoService } from './session-info.service';
import { AppContext } from './shared/app-context';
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
export class AppComponent implements AfterViewInit {

  readonly #sessionInfoService = inject(SessionInfoService);
  readonly #app = inject(AppContext);

  bootstrapping = true;
  error = false;

  ngAfterViewInit(): void {
    this.bootstrap();
  }

  bootstrap(): void {
    this.#sessionInfoService.get()
      .subscribe({
        next: sessionInfo => {
          if (sessionInfo.data.user && !localStorage.getItem('authenticated')) {
            localStorage.setItem('authenticated', 'true');
          }

          if (!sessionInfo.data.user && localStorage.getItem('authenticated')) {
            localStorage.removeItem('authenticated');
          }

          this.#app.setSessionInfo(sessionInfo);
          this.bootstrapping = false;
        },
        error: () => {
          this.error = true;
        },
      });
  }
}
