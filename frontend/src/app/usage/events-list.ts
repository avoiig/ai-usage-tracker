import { CurrencyPipe, DatePipe, DecimalPipe } from '@angular/common';
import { Component, input, output } from '@angular/core';
import { Tool, TOOL_META, UsageEvent } from './usage.models';

@Component({
  selector: 'app-events-list',
  imports: [CurrencyPipe, DatePipe, DecimalPipe],
  template: `
    <section class="panel" aria-label="Eventos recentes">
      <header class="panel-header">
        <h3>Eventos recentes</h3>
        <p>Todos os meses, do mais novo para o mais antigo</p>
      </header>
      <div class="table-wrap">
        <table>
          <thead>
            <tr>
              <th>Data (UTC)</th>
              <th>Ferramenta</th>
              <th class="num">Quantidade</th>
              <th class="num">Custo</th>
            </tr>
          </thead>
          <tbody>
            @for (event of events(); track event.event_id) {
              <tr>
                <td class="date">{{ event.timestamp | date: 'dd/MM/yyyy HH:mm' : 'UTC' }}</td>
                <td class="tool">{{ toolLabel(event.tool) }}</td>
                <td class="num">
                  {{ event.quantity | number: '1.0-2' }}
                  <span class="unit">{{ toolUnit(event.tool) }}</span>
                </td>
                <td class="num cost">
                  {{ event.cost_usd | currency: 'USD' : 'symbol' : '1.2-2' }}
                </td>
              </tr>
            }
          </tbody>
        </table>
      </div>
      @if (hasMore()) {
        <div class="actions">
          @if (loadMoreFailed()) {
            <p role="alert">Não foi possível carregar mais eventos.</p>
          }
          <button
            type="button"
            class="soft-button load-more"
            (click)="loadMore.emit()"
            [disabled]="loadingMore()"
          >
            {{ loadingMore() ? 'Carregando…' : 'Carregar mais' }}
          </button>
        </div>
      }
    </section>
  `,
  styles: `
    .date {
      font-variant-numeric: tabular-nums;
    }
    .actions {
      display: grid;
      justify-items: center;
      gap: 0.75rem;
      margin-top: 1.25rem;
    }
    .actions p {
      margin: 0;
      font-size: 0.9rem;
      color: var(--danger);
    }
    @media (max-width: 40rem) {
      tbody tr {
        grid-template: 'tool cost' 'date quantity' / 1fr auto;
      }
      .tool {
        grid-area: tool;
        font-weight: 600;
      }
      .cost {
        grid-area: cost;
      }
      .date {
        grid-area: date;
        color: var(--ink-muted);
      }
    }
  `,
})
export class EventsList {
  readonly events = input.required<UsageEvent[]>();
  readonly hasMore = input(false);
  readonly loadingMore = input(false);
  readonly loadMoreFailed = input(false);
  readonly loadMore = output<void>();

  protected toolLabel(tool: Tool): string {
    return TOOL_META[tool]?.label ?? tool;
  }

  protected toolUnit(tool: Tool): string {
    return TOOL_META[tool]?.unit ?? '';
  }
}
