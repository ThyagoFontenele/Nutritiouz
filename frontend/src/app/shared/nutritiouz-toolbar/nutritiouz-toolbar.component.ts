
import { Component, input } from '@angular/core';
import { MatButtonModule } from '@angular/material/button';
import { MatIconModule } from '@angular/material/icon';
import { MatToolbarModule } from '@angular/material/toolbar';
import { Params, RouterLink } from '@angular/router';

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
  /** Query params da tela de destino do voltar, ex.: a aba que ela deve abrir. */
  backQueryParams = input<Params | null>(null);
  title = input('Nutritiouz');
}
