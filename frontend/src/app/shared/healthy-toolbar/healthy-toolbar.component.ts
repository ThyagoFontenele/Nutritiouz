
import { Component, input } from '@angular/core';
import { MatButtonModule } from '@angular/material/button';
import { MatIconModule } from '@angular/material/icon';
import { MatToolbarModule } from '@angular/material/toolbar';
import { RouterLink } from '@angular/router';

@Component({
  selector: 'app-healthy-toolbar',
  imports: [
    RouterLink,
    MatToolbarModule,
    MatIconModule,
    MatButtonModule
],
  templateUrl: './healthy-toolbar.component.html',
  styleUrl: './healthy-toolbar.component.scss',
})
export class HealthyToolbarComponent {

  backButton = input(false);

  title = 'Healthy';
}
