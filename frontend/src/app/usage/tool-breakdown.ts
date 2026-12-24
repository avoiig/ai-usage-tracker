import { CurrencyPipe, DecimalPipe, PercentPipe } from '@angular/common';
import { Component, computed, input } from '@angular/core';
import { Tool, TOOL_META, ToolUsage } from './usage.models';

interface ToolRow {
  key: Tool;
  label: string;
  unit: string;
  usage: ToolUsage;
  /** Parte do custo do mês, de 0 a 1. */
  costShare: number;
}

@Component({
  selector: 'app-tool-breakdown',
  imports: [CurrencyPipe, DecimalPipe, PercentPipe],
  template: `
    <section class="panel" aria-label="Consumo por ferramenta">
      <header class="panel-header">
        <h3>Detalhamento por ferramenta</h3>
        <p>Do maior para o menor custo</p>
      </header>
      <div class="table-wrap">
        <table>
          <thead>
            <tr>
              <th>Ferramenta</th>
              <th class="num">Quantidade</th>
              <th class="num">Eventos</th>
              <th class="num">Custo</th>
              <th class="num">% do custo</th>
            </tr>
          </thead>
          <tbody>
            @for (row of rows(); track row.key) {
              <tr>
                <td class="tool">{{ row.label }}</td>
                <td class="num">
                  {{ row.usage.quantity | number: '1.0-2' }}
                  <span class="unit">{{ row.unit }}</span>
                </td>
                <td class="num events">{{ row.usage.events }}</td>
                <td class="num cost">
                  {{ row.usage.cost_usd | currency: 'USD' : 'symbol' : '1.2-2' }}
                </td>
                <td class="num">
                  <div class="share">
                    <span class="track" aria-hidden="true">
                      <span class="fill" [style.width.%]="row.costShare * 100"></span>
                    </span>
                    <span class="percent">{{ row.costShare | percent: '1.0-0' }}</span>
                  </div>
                </td>
              </tr>
            }
          </tbody>
        </table>
      </div>
    </section>
  `,
  styles: `
    .tool {
      font-weight: 600;
    }
    .share {
      display: flex;
      align-items: center;
      justify-content: flex-end;
      gap: 0.75rem;
    }
    .track {
      width: 9rem;
      height: 0.7rem;
      padding: 2px;
      border-radius: 999px;
      box-shadow: var(--inset);
    }
    .fill {
      display: block;
      height: 100%;
      border-radius: 999px;
      background: var(--accent-strong);
    }
    .percent {
      min-width: 2.75rem;
    }
    @media (max-width: 48rem) {
      .track {
        display: none;
      }
    }
    @media (max-width: 40rem) {
      tbody tr {
        grid-template: 'tool tool cost' 'quantity events share' / auto 1fr auto;
      }
      .tool {
        grid-area: tool;
      }
      .cost {
        grid-area: cost;
      }
      .events {
        text-align: left;
      }
      .events::before {
        content: 'Eventos: ';
      }
      .percent::after {
        content: ' do custo';
      }
    }
  `,
})
export class ToolBreakdown {
  readonly byTool = input.required<Partial<Record<Tool, ToolUsage>>>();

  protected readonly rows = computed<ToolRow[]>(() => {
    const entries = Object.entries(this.byTool()) as [Tool, ToolUsage][];
    const totalCost = entries.reduce((sum, [, usage]) => sum + usage.cost_usd, 0);

    return entries
      .map(([key, usage]) => ({
        key,
        label: TOOL_META[key]?.label ?? key,
        unit: TOOL_META[key]?.unit ?? '',
        usage,
        costShare: totalCost > 0 ? usage.cost_usd / totalCost : 0,
      }))
      .sort((a, b) => b.usage.cost_usd - a.usage.cost_usd);
  });
}
