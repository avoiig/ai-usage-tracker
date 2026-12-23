import { CurrencyPipe, DatePipe } from '@angular/common';
import { Component, input } from '@angular/core';
import { Summary } from './usage.models';

@Component({
  selector: 'app-summary-cards',
  imports: [CurrencyPipe, DatePipe],
  template: `
    <section class="cards" aria-label="Resumo do mês">
      <article class="card">
        <span class="label">Custo total</span>
        <strong class="value">{{ summary().total_cost_usd | currency: 'USD' : 'symbol' : '1.2-2' }}</strong>
      </article>
      <article class="card">
        <span class="label">Total de eventos</span>
        <strong class="value">{{ summary().total_events }}</strong>
      </article>
      <article class="card">
        <span class="label">Última atividade</span>
        <strong class="value">
          @if (summary().last_activity; as last) {
            {{ last | date: 'dd/MM/yyyy HH:mm' : 'UTC' }} UTC
          } @else {
            —
          }
        </strong>
      </article>
    </section>
  `,
  styles: `
    .cards {
      display: grid;
      grid-template-columns: repeat(auto-fit, minmax(12rem, 1fr));
      gap: 1rem;
      margin-bottom: 1.5rem;
    }
    .card {
      background: #fff;
      border: 1px solid #e5e7eb;
      border-top: 3px solid #ec7000;
      border-radius: 0.75rem;
      padding: 1rem 1.25rem;
      box-shadow: 0 1px 3px rgba(16, 24, 40, 0.05);
    }
    .label {
      display: block;
      font-size: 0.75rem;
      font-weight: 600;
      text-transform: uppercase;
      letter-spacing: 0.04em;
      color: #6b7280;
      margin-bottom: 0.35rem;
    }
    .value {
      font-size: 1.35rem;
      color: #14213d;
    }
  `,
})
export class SummaryCards {
  readonly summary = input.required<Summary>();
}
