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
      gap: 1.25rem;
      margin-bottom: 1.75rem;
    }
    .card {
      background: #eaedf2;
      border: none;
      border-top: 3px solid #ff6400;
      border-radius: 1.25rem;
      padding: 1.25rem 1.4rem;
      box-shadow:
        8px 8px 18px #cfd4dc,
        -8px -8px 18px #ffffff;
    }
    .label {
      display: block;
      font-size: 0.72rem;
      font-weight: 600;
      text-transform: uppercase;
      letter-spacing: 0.05em;
      color: #6b7280;
      margin-bottom: 0.45rem;
    }
    .value {
      font-size: 1.35rem;
      color: #3c3f45;
    }
  `,
})
export class SummaryCards {
  readonly summary = input.required<Summary>();
}
