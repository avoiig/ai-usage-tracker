import { HttpErrorResponse } from '@angular/common/http';
import { TestBed } from '@angular/core/testing';
import { of, Subject, throwError } from 'rxjs';
import { UsageApi } from './usage-api';
import { EventsPage, Summary } from './usage.models';
import { UsagePage } from './usage-page';

const sampleSummary: Summary = {
  developer_id: 'dev-123',
  month: '2026-12',
  total_cost_usd: 33.23,
  total_events: 3,
  by_tool: {
    devin: { quantity: 14.5, cost_usd: 32.63, events: 2 },
    copilot: { quantity: 15, cost_usd: 0.6, events: 1 },
  },
  last_activity: '2026-12-20T10:30:00Z',
};

const sampleEvents: EventsPage = {
  items: [
    {
      event_id: 'evt-1',
      tool: 'devin',
      quantity: 12.5,
      cost_usd: 28.13,
      timestamp: '2026-12-20T10:30:00Z',
    },
  ],
};

function setup(api: Partial<UsageApi>) {
  TestBed.configureTestingModule({ providers: [{ provide: UsageApi, useValue: api }] });
  const fixture = TestBed.createComponent(UsagePage);
  fixture.detectChanges();
  return fixture;
}

function submitSearch(el: HTMLElement, developerId: string, month = '2026-12') {
  const devInput = el.querySelector('input[type="text"]') as HTMLInputElement;
  const monthInput = el.querySelector('input[type="month"]') as HTMLInputElement;
  const form = el.querySelector('form') as HTMLFormElement;

  devInput.value = developerId;
  devInput.dispatchEvent(new Event('input'));
  monthInput.value = month;
  monthInput.dispatchEvent(new Event('input'));
  form.dispatchEvent(new Event('submit'));
}

describe('UsagePage', () => {
  it('mostra carregando enquanto a API não responde', () => {
    const fixture = setup({
      getSummary: () => new Subject<Summary>(),
      getEvents: () => new Subject<EventsPage>(),
    });

    submitSearch(fixture.nativeElement, 'dev-123');
    fixture.detectChanges();

    expect(fixture.nativeElement.textContent).toContain('Carregando…');
  });

  it('sucesso mostra custo total, total de eventos e última atividade', () => {
    const fixture = setup({
      getSummary: () => of(sampleSummary),
      getEvents: () => of(sampleEvents),
    });

    submitSearch(fixture.nativeElement, 'dev-123');
    fixture.detectChanges();

    const text = fixture.nativeElement.textContent;
    expect(text).toContain('33.23');
    expect(text).toContain('3');
    expect(text).toContain('20/12/2026 10:30');
  });

  it('sucesso mostra uma linha por ferramenta usada e a lista de eventos', () => {
    const fixture = setup({
      getSummary: () => of(sampleSummary),
      getEvents: () => of(sampleEvents),
    });

    submitSearch(fixture.nativeElement, 'dev-123');
    fixture.detectChanges();

    const breakdown = fixture.nativeElement.querySelector('app-tool-breakdown')?.textContent ?? '';
    expect(breakdown).toContain('Devin');
    expect(breakdown).toContain('GitHub Copilot');
    expect(breakdown).not.toContain('Amazon Bedrock');
    const eventsList = fixture.nativeElement.querySelector('app-events-list')?.textContent ?? '';
    expect(eventsList).toContain('28.13');
  });

  it('404 mostra o estado vazio, não o de erro', () => {
    const notFound = new HttpErrorResponse({ status: 404, statusText: 'Not Found' });
    const fixture = setup({
      getSummary: () => throwError(() => notFound),
      getEvents: () => throwError(() => notFound),
    });

    submitSearch(fixture.nativeElement, 'dev-inexistente');
    fixture.detectChanges();

    const text = fixture.nativeElement.textContent;
    expect(text).toContain('Nenhum consumo encontrado');
    expect(text).not.toContain('Não foi possível carregar');
  });

  it('total_events = 0 mostra o estado vazio', () => {
    const fixture = setup({
      getSummary: () => of({ ...sampleSummary, total_events: 0, total_cost_usd: 0, by_tool: {}, last_activity: null }),
      getEvents: () => of({ items: [] }),
    });

    submitSearch(fixture.nativeElement, 'dev-123');
    fixture.detectChanges();

    expect(fixture.nativeElement.textContent).toContain('Nenhum consumo encontrado');
  });

  it('500 mostra o estado de erro', () => {
    const serverError = new HttpErrorResponse({ status: 500, statusText: 'Internal Server Error' });
    const fixture = setup({
      getSummary: () => throwError(() => serverError),
      getEvents: () => of(sampleEvents),
    });

    submitSearch(fixture.nativeElement, 'dev-123');
    fixture.detectChanges();

    expect(fixture.nativeElement.textContent).toContain('Não foi possível carregar');
  });

  it('a resposta de uma busca antiga não sobrescreve a mais nova', () => {
    const firstSummary = new Subject<Summary>();
    const secondSummary = new Subject<Summary>();
    let call = 0;

    const fixture = setup({
      getSummary: () => (++call === 1 ? firstSummary : secondSummary),
      getEvents: () => of(sampleEvents),
    });

    submitSearch(fixture.nativeElement, 'dev-1');
    submitSearch(fixture.nativeElement, 'dev-2');

    secondSummary.next({ ...sampleSummary, developer_id: 'dev-2', total_cost_usd: 99.99 });
    secondSummary.complete();
    firstSummary.next({ ...sampleSummary, developer_id: 'dev-1', total_cost_usd: 11.11 });
    firstSummary.complete();
    fixture.detectChanges();

    const text = fixture.nativeElement.textContent;
    expect(text).toContain('99.99');
    expect(text).not.toContain('11.11');
  });
});
