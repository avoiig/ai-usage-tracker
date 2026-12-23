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
      background: #fff;
      border: 1px solid #e5e7eb;
      border-radius: 0.75rem;
      padding: 1.25rem;
      box-shadow: 0 1px 3px rgba(16, 24, 40, 0.05);
    }
    h2 {
      margin: 0 0 1rem;
      font-size: 1rem;
      color: #14213d;
    }
    .table-wrap {
      overflow-x: auto;
    }
    table {
      width: 100%;
      border-collapse: collapse;
      font-size: 0.9rem;
    }
    th,
    td {
      text-align: left;
      padding: 0.65rem 0.75rem;
      border-bottom: 1px solid #f0f1f4;
    }
    th {
      font-size: 0.75rem;
      text-transform: uppercase;
      letter-spacing: 0.04em;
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
      margin-top: 1rem;
      display: flex;
      justify-content: center;
    }
    .load-more {
      border: 1px solid #d1d5db;
      background: #fff;
      color: #14213d;
      padding: 0.5rem 1.25rem;
      border-radius: 0.5rem;
      font-weight: 600;
      cursor: pointer;
    }
    .load-more:hover:not(:disabled) {
      border-color: #ec7000;
      color: #ec7000;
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
