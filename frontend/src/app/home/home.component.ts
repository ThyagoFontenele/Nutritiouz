
import { Component } from '@angular/core';

import { NutritiouzToolbarComponent } from '../shared/nutritiouz-toolbar/nutritiouz-toolbar.component';

@Component({
  selector: 'app-home',
  imports: [
    NutritiouzToolbarComponent
],
  templateUrl: './home.component.html',
  styleUrl: './home.component.scss',
})
export class HomeComponent {

}
