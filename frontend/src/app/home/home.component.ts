
import { Component } from '@angular/core';

import { NutritiouzToolbarComponent } from '../shared/nutritiouz-toolbar/nutritiouz-toolbar.component';
import { MatButton, MatFabButton } from '@angular/material/button';
import { MatIcon } from '@angular/material/icon';

@Component({
  selector: 'app-home',
  imports: [
    NutritiouzToolbarComponent,
    MatButton,
    MatFabButton,
    MatIcon
],
  templateUrl: './home.component.html',
  styleUrl: './home.component.scss',
})
export class HomeComponent {

}
