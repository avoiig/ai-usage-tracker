import { CurrencyPipe, DatePipe, DecimalPipe } from '@angular/common';
import { Component, input, output } from '@angular/core';
import { Tool, TOOL_META, UsageEvent } from './usage.models';

@Component({
  selector: 'app-events-list',
  imports: [CurrencyPipe, DatePipe, DecimalPipe],
  template: `
    <section class="panel" aria-label="Eventos recentes">
      <h2>Eventos recentes</h2>
      <div class="table-wrap">
        <table>
          <thead>
            <tr>
              <th>Data (UTC)</th>
              <th>Ferramenta</th>
              <th class="num">Quantidade</th>
              <th class="num">Custo (USD)</th>
            </tr>
          </thead>
          <tbody>
            @for (event of events(); track event.event_id) {
              <tr>
                <td class="mono">{{ event.timestamp | date: 'dd/MM/yyyy HH:mm' : 'UTC' }}</td>
                <td>{{ toolLabel(event.tool) }}</td>
                <td class="num">{{ event.quantity | number: '1.0-2' }} {{ toolUnit(event.tool) }}</td>
                <td class="num">{{ event.cost_usd | currency: 'USD' : 'symbol' : '1.2-2' }}</td>
              </tr>
            }
          </tbody>
        </table>
      </div>
      @if (hasMore()) {
        <div class="actions">
          <button type="button" class="load-more" (click)="loadMore.emit()" [disabled]="loadingMore()">
            {{ loadingMore() ? 'Carregando…' : 'Carregar mais' }}
          </button>
        </div>
      }
    </section>
  `,
  styles: `
    .panel {
      background: #eaedf2;
      border: none;
      border-radius: 1.25rem;
      padding: 1.4rem 1.5rem;
      box-shadow:
        8px 8px 18px #cfd4dc,
        -8px -8px 18px #ffffff;
    }
    h2 {
      margin: 0 0 1rem;
      font-size: 1rem;
      color: #3c3f45;
    }
    .table-wrap {
      overflow-x: auto;
    }
    table {
      width: 100%;
      border-collapse: collapse;
      font-size: 0.9rem;
      color: #3c3f45;
    }
    th,
    td {
      text-align: left;
      padding: 0.7rem 0.75rem;
      border-bottom: 1px solid rgba(60, 63, 69, 0.08);
    }
    th {
      font-size: 0.72rem;
      text-transform: uppercase;
      letter-spacing: 0.05em;
      color: #6b7280;
    }
    tbody tr:last-child td {
      border-bottom: none;
    }
    .num {
      text-align: right;
      font-variant-numeric: tabular-nums;
    }
    .mono {
      font-variant-numeric: tabular-nums;
      white-space: nowrap;
    }
    .actions {
      margin-top: 1.25rem;
      display: flex;
      justify-content: center;
    }
    .load-more {
      border: none;
      background: #eaedf2;
      color: #3c3f45;
      padding: 0.65rem 1.4rem;
      border-radius: 0.85rem;
      font-weight: 600;
      cursor: pointer;
      box-shadow:
        4px 4px 10px #cfd4dc,
        -4px -4px 10px #ffffff;
      transition: color 0.15s ease, box-shadow 0.15s ease;
    }
    .load-more:hover:not(:disabled) {
      color: #ff6400;
    }
    .load-more:active:not(:disabled) {
      box-shadow:
        inset 3px 3px 7px #d1d5dc,
        inset -3px -3px 7px #ffffff;
    }
    .load-more:disabled {
      opacity: 0.6;
      cursor: not-allowed;
    }
  `,
})
export class EventsList {
  readonly events = input.required<UsageEvent[]>();
  readonly hasMore = input(false);
  readonly loadingMore = input(false);
  readonly loadMore = output<void>();

  protected toolLabel(tool: Tool): string {
    return TOOL_META[tool]?.label ?? tool;
  }

  protected toolUnit(tool: Tool): string {
    return TOOL_META[tool]?.unit ?? '';
  }
}
