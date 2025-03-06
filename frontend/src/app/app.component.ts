import { CommonModule } from '@angular/common';
import { AfterViewInit, ChangeDetectorRef, Component } from '@angular/core';
import { MatToolbar } from '@angular/material/toolbar';
import { RouterOutlet } from '@angular/router';

import { SessionInfoService } from './session-info.service';
import { AppContext } from './shared/app-context';

@Component({
  selector: 'app-root',
  imports: [
    CommonModule,
    RouterOutlet,
    MatToolbar,
  ],
  templateUrl: './app.component.html',
  styleUrl: './app.component.scss',
})
export class AppComponent implements AfterViewInit {

  title = 'Healthy';
  showSpinner = true;
  error = false;

  // private sessionInfo: SessionInfo;

  constructor(private readonly changeDetectorRef: ChangeDetectorRef,
              private readonly sessionInfoService: SessionInfoService,
              private readonly app: AppContext) {
  }

  ngAfterViewInit(): void {
    this.bootstrap();
  }

  bootstrap(): void {
    this.error = false;
    this.changeDetectorRef.detectChanges();

    this.sessionInfoService.get()
      .subscribe({
        next: sessionInfo => {
          // this.sessionInfo = sessionInfo;
          this.showSpinner = false;
          this.app.setSessionInfo(sessionInfo);
        },
        error: () => {
          this.error = true;
          this.changeDetectorRef.detectChanges();
        },
      });
  }
}
