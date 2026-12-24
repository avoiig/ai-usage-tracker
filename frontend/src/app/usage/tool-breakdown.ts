import { CurrencyPipe, DecimalPipe } from '@angular/common';
import { Component, computed, input } from '@angular/core';
import { Tool, TOOL_META, ToolUsage } from './usage.models';

interface ToolRow {
  key: Tool;
  label: string;
  unit: string;
  usage: ToolUsage;
}

@Component({
  selector: 'app-tool-breakdown',
  imports: [CurrencyPipe, DecimalPipe],
  template: `
    <section class="panel" aria-label="Consumo por ferramenta">
      <h2>Detalhamento por ferramenta</h2>
      <div class="table-wrap">
        <table>
          <thead>
            <tr>
              <th>Ferramenta</th>
              <th class="num">Quantidade</th>
              <th class="num">Eventos</th>
              <th class="num">Custo (USD)</th>
            </tr>
          </thead>
          <tbody>
            @for (row of rows(); track row.key) {
              <tr>
                <td>
                  <span class="badge" [attr.data-tool]="row.key">{{ row.label }}</span>
                </td>
                <td class="num">{{ row.usage.quantity | number: '1.0-2' }} {{ row.unit }}</td>
                <td class="num">{{ row.usage.events }}</td>
                <td class="num">{{ row.usage.cost_usd | currency: 'USD' : 'symbol' : '1.2-2' }}</td>
              </tr>
            }
          </tbody>
        </table>
      </div>
    </section>
  `,
  styles: `
    .panel {
      background: #eaedf2;
      border: none;
      border-radius: 1.25rem;
      padding: 1.4rem 1.5rem;
      margin-bottom: 1.75rem;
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
    .badge {
      display: inline-block;
      padding: 0.25rem 0.65rem;
      border-radius: 999px;
      font-size: 0.8rem;
      font-weight: 600;
      background: #eaedf2;
      color: #3c3f45;
      box-shadow:
        inset 2px 2px 4px #d1d5dc,
        inset -2px -2px 4px #ffffff;
    }
    .badge[data-tool='devin'] {
      color: #cc5000;
    }
    .badge[data-tool='copilot'] {
      color: #3c3f45;
    }
    .badge[data-tool='bedrock'] {
      color: #5b5f66;
    }
  `,
})
export class ToolBreakdown {
  readonly byTool = input.required<Partial<Record<Tool, ToolUsage>>>();

  protected readonly rows = computed<ToolRow[]>(() => {
    const data = this.byTool();
    return (Object.keys(data) as Tool[])
      .filter((key) => data[key] !== undefined)
      .map((key) => ({
        key,
        label: TOOL_META[key]?.label ?? key,
        unit: TOOL_META[key]?.unit ?? '',
        usage: data[key]!,
      }));
  });
}
