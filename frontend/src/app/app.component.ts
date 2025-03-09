import { CommonModule } from '@angular/common';
import { AfterViewInit, Component } from '@angular/core';
import { MatButtonModule } from '@angular/material/button';
import { MatProgressSpinnerModule } from '@angular/material/progress-spinner';
import { RouterOutlet } from '@angular/router';

import { SessionInfoService } from './session-info.service';
import { AppContext } from './shared/app-context';
import { HealthyToolbarComponent } from './shared/healthy-toolbar/healthy-toolbar.component';

@Component({
  selector: 'app-root',
  imports: [
    CommonModule,
    RouterOutlet,
    MatButtonModule,
    MatProgressSpinnerModule,
    HealthyToolbarComponent,
  ],
  templateUrl: './app.component.html',
  styleUrl: './app.component.scss',
})
export class AppComponent implements AfterViewInit {

  bootstrapping = true;
  error = false;

  constructor(private readonly sessionInfoService: SessionInfoService,
              private readonly app: AppContext) {
  }

  ngAfterViewInit(): void {
    this.bootstrap();
  }

  bootstrap(): void {
    this.sessionInfoService.get()
      .subscribe({
        next: sessionInfo => {
          if (sessionInfo.data.user && !localStorage.getItem('authenticated')) {
            localStorage.setItem('authenticated', 'true');
          }

          if (!sessionInfo.data.user && localStorage.getItem('authenticated')) {
            localStorage.removeItem('authenticated');
          }

          this.app.setSessionInfo(sessionInfo);
          this.bootstrapping = false;
        },
        error: () => {
          this.error = true;
        },
      });
  }
}
