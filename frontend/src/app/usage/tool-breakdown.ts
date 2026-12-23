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
      background: #fff;
      border: 1px solid #e5e7eb;
      border-radius: 0.75rem;
      padding: 1.25rem;
      margin-bottom: 1.5rem;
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
    .badge {
      display: inline-block;
      padding: 0.2rem 0.6rem;
      border-radius: 999px;
      font-size: 0.8rem;
      font-weight: 600;
      background: #f3f4f6;
      color: #1f2937;
    }
    .badge[data-tool='devin'] {
      background: #fff4ea;
      color: #c25900;
    }
    .badge[data-tool='copilot'] {
      background: #eff6ff;
      color: #1d4ed8;
    }
    .badge[data-tool='bedrock'] {
      background: #f5f3ff;
      color: #6d28d9;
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
