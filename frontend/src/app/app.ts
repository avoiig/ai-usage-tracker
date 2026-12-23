import { Component } from '@angular/core';
import { UsagePage } from './usage/usage-page';

@Component({
  selector: 'app-root',
  imports: [UsagePage],
  template: '<app-usage-page />',
})
export class App {}
