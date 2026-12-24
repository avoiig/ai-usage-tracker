/** Contrato da API (seção 05 do enunciado). */

export type Tool = 'devin' | 'copilot' | 'bedrock';

export interface ToolMeta {
  label: string;
  unit: string;
}

export const TOOL_META: Record<Tool, ToolMeta> = {
  devin: { label: 'Devin', unit: 'ACUs' },
  copilot: { label: 'GitHub Copilot', unit: 'requisições' },
  bedrock: { label: 'Amazon Bedrock', unit: 'tokens' },
};

export interface ToolUsage {
  quantity: number;
  cost_usd: number;
  events: number;
}

export interface Summary {
  developer_id: string;
  month: string;
  total_cost_usd: number;
  total_events: number;
  /** Só traz as ferramentas usadas no mês. */
  by_tool: Partial<Record<Tool, ToolUsage>>;
  last_activity: string | null;
}

export interface UsageEvent {
  event_id: string;
  tool: Tool;
  quantity: number;
  cost_usd: number;
  timestamp: string;
}

export interface EventsPage {
  items: UsageEvent[];
  next_token?: string;
}

/**
 * Estado da tela. Com uma união, "carregando com erro" ou "sucesso sem dados"
 * nem chegam a compilar, o que não aconteceria com três booleanos soltos.
 */
export type UsageState =
  | { status: 'idle' }
  | { status: 'loading' }
  /** latestMonth (AAAA-MM): mês do evento mais recente, se a pessoa tiver algum. */
  | { status: 'empty'; latestMonth?: string }
  | { status: 'error'; message: string }
  | {
      status: 'success';
      summary: Summary;
      events: UsageEvent[];
      nextToken?: string;
      loadingMore: boolean;
      loadMoreFailed: boolean;
    };
