
import { Component, input } from '@angular/core';
import { MatButtonModule } from '@angular/material/button';
import { MatIconModule } from '@angular/material/icon';
import { MatToolbarModule } from '@angular/material/toolbar';
import { RouterLink } from '@angular/router';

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

  backButton = input(false);
  isAuthenticated = input.required<boolean>();

  title = 'Nutritiouz';
}
