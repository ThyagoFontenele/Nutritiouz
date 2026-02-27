
import { Component, input, inject } from '@angular/core';
import { MatButtonModule } from '@angular/material/button';
import { MatIconModule } from '@angular/material/icon';
import { MatToolbarModule } from '@angular/material/toolbar';
import { Router, RouterLink } from '@angular/router';
import { AppContext } from '../../app-context';

@Component({
  selector: 'app-nutritiouz-toolbar',
  imports: [
    RouterLink,
    MatToolbarModule,
    MatIconModule,
    MatButtonModule
],
  templateUrl: './nutritiouz-toolbar.component.html',
  styleUrl: './nutritiouz-toolbar.component.scss',
})
export class NutritiouzToolbarComponent {

  readonly #router = inject(Router);
  readonly #appContext = inject(AppContext);

  backButton = input(false);
  title = input('Nutritiouz');

  isAuthenticated(): boolean {
    return !!this.#appContext.user;
  }

  goToProfile(): void {
    this.#router.navigate(['/profile']);
  }
}
