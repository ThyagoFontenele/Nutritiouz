import { CommonModule } from '@angular/common';
import { Component } from '@angular/core';

import { HealthyToolbarComponent } from '../shared/healthy-toolbar/healthy-toolbar.component';

@Component({
  selector: 'app-home',
  imports: [
    CommonModule,
    HealthyToolbarComponent,
  ],
  templateUrl: './home.component.html',
  styleUrl: './home.component.scss',
})
export class HomeComponent {

}
