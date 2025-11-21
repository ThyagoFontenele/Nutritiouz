
import { Component } from '@angular/core';

import { HealthyToolbarComponent } from '../shared/healthy-toolbar/healthy-toolbar.component';

@Component({
  selector: 'app-home',
  imports: [
    HealthyToolbarComponent
],
  templateUrl: './home.component.html',
  styleUrl: './home.component.scss',
})
export class HomeComponent {

}
