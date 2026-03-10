import { ChangeDetectionStrategy, Component, inject } from '@angular/core';
import { MatButtonModule } from '@angular/material/button';
import { MatIconModule } from '@angular/material/icon';
import { Router } from '@angular/router';

import { AppContext } from '../../app-context';
import { User } from '../user';
import { NutritiouzToolbarComponent } from '../../shared/nutritiouz-toolbar/nutritiouz-toolbar.component';
import { PersonalDataCardComponent } from '../../shared/personal-data-card/personal-data-card.component';
import { PreferencesGoalsCardComponent } from '../../shared/preferences-goals-card/preferences-goals-card.component';

@Component({
  selector: 'app-user-profile',
  templateUrl: './user-profile.component.html',
  styleUrl: './user-profile.component.scss',
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [
    MatButtonModule,
    MatIconModule,
    NutritiouzToolbarComponent,
    PersonalDataCardComponent,
    PreferencesGoalsCardComponent,
  ],
})
export class UserProfileComponent {
  readonly #router = inject(Router);
  readonly #app = inject(AppContext);

  get user(): User {
    return this.#app.user!;
  }

  goToEdit(): void {
    this.#router.navigate(['/profile/edit']);
  }
}
