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
  const devInput = el.querySelector('input') as HTMLInputElement;
  const monthSelect = el.querySelector('select') as HTMLSelectElement;
  const form = el.querySelector('form') as HTMLFormElement;

  devInput.value = developerId;
  devInput.dispatchEvent(new Event('input'));
  monthSelect.value = month;
  monthSelect.dispatchEvent(new Event('change'));
  form.dispatchEvent(new Event('submit'));
}

describe('UsagePage', () => {
  it('consulta um developer_id digitado, fora das sugestões', () => {
    const getSummary = vi.fn(() => of(sampleSummary));
    const getEvents = vi.fn(() => of(sampleEvents));
    const fixture = setup({ getSummary, getEvents });

    submitSearch(fixture.nativeElement, '  dev-999 ');

    expect(getSummary).toHaveBeenCalledWith('dev-999', expect.any(String));
    expect(getEvents).toHaveBeenCalledWith('dev-999', 20);
  });

  it('uma busca nova descarta o "carregar mais" pendente da busca anterior', () => {
    const pendingPage = new Subject<EventsPage>();
    const fixture = setup({
      getSummary: () => of(sampleSummary),
      getEvents: (_id: string, _limit?: number, token?: string) =>
        token ? pendingPage : of({ ...sampleEvents, next_token: 'pagina-2' }),
    });
    const el: HTMLElement = fixture.nativeElement;

    submitSearch(el, 'dev-123');
    fixture.detectChanges();
    (el.querySelector('.load-more') as HTMLButtonElement).click();
    submitSearch(el, 'dev-456');

    pendingPage.next({
      items: [{ ...sampleEvents.items[0], event_id: 'evt-antigo', cost_usd: 77.77 }],
    });
    fixture.detectChanges();

    expect(el.textContent).toContain('28.13');
    expect(el.textContent).not.toContain('77.77');
  });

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

    submitSearch(fixture.nativeElement, 'dev-789');
    fixture.detectChanges();

    const text = fixture.nativeElement.textContent;
    expect(text).toContain('Nenhum consumo encontrado');
    expect(text).not.toContain('Não foi possível carregar');
  });

  it('total_events = 0 mostra o estado vazio', () => {
    const fixture = setup({
      getSummary: () =>
        of({
          ...sampleSummary,
          total_events: 0,
          total_cost_usd: 0,
          by_tool: {},
          last_activity: null,
        }),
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

    submitSearch(fixture.nativeElement, 'dev-123');
    submitSearch(fixture.nativeElement, 'dev-456');

    secondSummary.next({ ...sampleSummary, developer_id: 'dev-2', total_cost_usd: 99.99 });
    secondSummary.complete();
    firstSummary.next({ ...sampleSummary, developer_id: 'dev-1', total_cost_usd: 11.11 });
    firstSummary.complete();
    fixture.detectChanges();

    const text = fixture.nativeElement.textContent;
    expect(text).toContain('99.99');
    expect(text).not.toContain('11.11');
  });

  it('"Tentar de novo" repete a busca que falhou, mesmo com o formulário alterado', () => {
    const getSummary = vi
      .fn()
      .mockReturnValueOnce(throwError(() => new HttpErrorResponse({ status: 500 })))
      .mockReturnValue(of(sampleSummary));
    const fixture = setup({ getSummary, getEvents: () => of(sampleEvents) });
    const el: HTMLElement = fixture.nativeElement;

    submitSearch(el, 'dev-123');
    fixture.detectChanges();
    const input = el.querySelector('input') as HTMLInputElement;
    input.value = 'dev-456';
    input.dispatchEvent(new Event('input'));
    (el.querySelector('.error button') as HTMLButtonElement).click();
    fixture.detectChanges();

    expect(getSummary.mock.calls[1]).toEqual(getSummary.mock.calls[0]);
    expect(el.textContent).toContain('33.23');
  });

  it('falha no "carregar mais" avisa, mantém a lista e permite tentar de novo', () => {
    const fixture = setup({
      getSummary: () => of(sampleSummary),
      getEvents: (_id: string, _limit?: number, token?: string) =>
        token
          ? throwError(() => new HttpErrorResponse({ status: 500 }))
          : of({ ...sampleEvents, next_token: 'pagina-2' }),
    });
    const el: HTMLElement = fixture.nativeElement;

    submitSearch(el, 'dev-123');
    fixture.detectChanges();
    const button = el.querySelector('.load-more') as HTMLButtonElement;
    button.click();
    fixture.detectChanges();

    expect(el.textContent).toContain('Não foi possível carregar mais eventos');
    expect(el.textContent).toContain('28.13');
    expect(button.disabled).toBe(false);
  });

  it('ordena as ferramentas por custo e mostra a parte de cada uma', () => {
    const by_tool = {
      copilot: { quantity: 10, cost_usd: 25, events: 1 },
      devin: { quantity: 1, cost_usd: 75, events: 1 },
    };
    const fixture = setup({
      getSummary: () => of({ ...sampleSummary, by_tool }),
      getEvents: () => of(sampleEvents),
    });

    submitSearch(fixture.nativeElement, 'dev-123');
    fixture.detectChanges();

    const rows = [...fixture.nativeElement.querySelectorAll('app-tool-breakdown tbody tr')].map(
      (row: Element) => row.textContent,
    );
    expect(rows[0]).toContain('Devin');
    expect(rows[0]).toContain('75%');
    expect(rows[1]).toContain('25%');
  });

  it('mês vazio oferece o mês do evento mais recente, mesmo fora dos 12 da lista', () => {
    const emptySummary = { ...sampleSummary, total_events: 0, by_tool: {}, last_activity: null };
    const oldEvent = { ...sampleEvents.items[0], timestamp: '2020-03-31T23:30:00Z' };
    const getSummary = vi.fn((_id: string, month: string) =>
      of(month === '2020-03' ? sampleSummary : emptySummary),
    );
    const fixture = setup({ getSummary, getEvents: () => of({ items: [oldEvent] }) });
    const el: HTMLElement = fixture.nativeElement;
    const currentMonth = (el.querySelector('select') as HTMLSelectElement).value;

    submitSearch(el, 'dev-123', currentMonth);
    fixture.detectChanges();
    expect(el.textContent).toContain('O evento mais recente é de março de 2020');

    (el.querySelector('.feedback button') as HTMLButtonElement).click();
    fixture.detectChanges();

    expect(getSummary).toHaveBeenLastCalledWith('dev-123', '2020-03');
    expect((el.querySelector('select') as HTMLSelectElement).value).toBe('2020-03');
    expect(el.textContent).toContain('33.23');
  });

  it('pessoa sem nenhum evento não recebe sugestão de mês', () => {
    const notFound = new HttpErrorResponse({ status: 404 });
    const fixture = setup({
      getSummary: () => throwError(() => notFound),
      getEvents: () => throwError(() => notFound),
    });

    submitSearch(fixture.nativeElement, 'dev-999');
    fixture.detectChanges();

    expect(fixture.nativeElement.textContent).toContain('Confira se o ID está correto');
    expect(fixture.nativeElement.querySelector('.feedback button')).toBeNull();
  });
});
