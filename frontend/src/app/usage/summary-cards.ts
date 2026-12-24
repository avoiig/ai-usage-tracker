import { CurrencyPipe, DatePipe } from '@angular/common';
import { Component, computed, input } from '@angular/core';
import { Summary } from './usage.models';

@Component({
  selector: 'app-summary-cards',
  imports: [CurrencyPipe, DatePipe],
  template: `
    <section class="cards" aria-label="Resumo do mês">
      <article class="panel card">
        <span class="icon-well" aria-hidden="true">
          <svg viewBox="0 0 24 24">
            <path
              d="M12 3v18M16.5 7.5C16 6 14.3 5.5 12 5.5c-2.5 0-4.5 1-4.5 3.200 0 4.600 9.500 2 9.500 6.600 0 2.200-2 3.200-5 3.200-2.600 0-4.500-.8-5-2.500"
            />
          </svg>
        </span>
        <div>
          <span class="label">Custo total</span>
          <strong class="value">{{
            summary().total_cost_usd | currency: 'USD' : 'symbol' : '1.2-2'
          }}</strong>
          <span class="note">
            média de {{ averageCost() | currency: 'USD' : 'symbol' : '1.2-2' }} por evento
          </span>
        </div>
      </article>
      <article class="panel card">
        <span class="icon-well" aria-hidden="true">
          <svg viewBox="0 0 24 24"><path d="M3 12h4l3-8 4 16 3-8h4" /></svg>
        </span>
        <div>
          <span class="label">Total de eventos</span>
          <strong class="value">{{ summary().total_events }}</strong>
          <span class="note">
            em {{ toolCount() }} {{ toolCount() === 1 ? 'ferramenta' : 'ferramentas' }}
          </span>
        </div>
      </article>
      <article class="panel card">
        <span class="icon-well" aria-hidden="true">
          <svg viewBox="0 0 24 24">
            <circle cx="12" cy="12" r="9" />
            <path d="M12 7v5l3 2" />
          </svg>
        </span>
        <div>
          <span class="label">Última atividade</span>
          @if (summary().last_activity; as last) {
            <strong class="value">{{ last | date: 'dd/MM/yyyy HH:mm' : 'UTC' }}</strong>
            <span class="note">horário UTC</span>
          } @else {
            <strong class="value">—</strong>
          }
        </div>
      </article>
    </section>
  `,
  styles: `
    .cards {
      display: grid;
      grid-template-columns: repeat(auto-fit, minmax(17rem, 1fr));
      gap: 1.5rem;
    }
    .card {
      display: flex;
      align-items: center;
      gap: 1rem;
      padding: 1.35rem 1.25rem;
    }
    .label,
    .value,
    .note {
      display: block;
    }
    .label {
      font-size: 0.85rem;
      font-weight: 600;
      color: var(--ink-muted);
    }
    .value {
      margin: 0.15rem 0;
      font-size: 1.4rem;
      letter-spacing: -0.01em;
      white-space: nowrap;
    }
    .note {
      font-size: 0.82rem;
      color: var(--ink-muted);
    }
  `,
})
export class SummaryCards {
  readonly summary = input.required<Summary>();

  protected readonly toolCount = computed(() => Object.keys(this.summary().by_tool).length);
  protected readonly averageCost = computed(() => {
    const { total_cost_usd, total_events } = this.summary();
    return total_events > 0 ? total_cost_usd / total_events : 0;
  });
}
