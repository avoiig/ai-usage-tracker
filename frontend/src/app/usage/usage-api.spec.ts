import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { TestBed } from '@angular/core/testing';
import { UsageApi } from './usage-api';

describe('UsageApi', () => {
  let api: UsageApi;
  let http: HttpTestingController;

  beforeEach(() => {
    TestBed.configureTestingModule({
      providers: [provideHttpClient(), provideHttpClientTesting()],
    });
    api = TestBed.inject(UsageApi);
    http = TestBed.inject(HttpTestingController);
  });

  afterEach(() => http.verify());

  it('consulta o health pelo prefixo /api', () => {
    let status = '';
    api.health().subscribe((res) => (status = res.status));

    http.expectOne('/api/health').flush({ status: 'ok' });

    expect(status).toBe('ok');
  });

  it('getSummary envia o mês e escapa o developer_id na URL', () => {
    let total = 0;
    api.getSummary('dev/especial 1', '2026-12').subscribe((res) => (total = res.total_cost_usd));

    const req = http.expectOne('/api/developers/dev%2Fespecial%201/summary?month=2026-12');
    expect(req.request.method).toBe('GET');
    req.flush({
      developer_id: 'dev/especial 1',
      month: '2026-12',
      total_cost_usd: 42.5,
      total_events: 2,
      by_tool: {},
      last_activity: null,
    });

    expect(total).toBe(42.5);
  });

  it('getEvents envia o limit e o next_token quando informado', () => {
    let count = 0;
    api.getEvents('dev-123', 10, 'tok123').subscribe((res) => (count = res.items.length));

    const req = http.expectOne('/api/developers/dev-123/events?limit=10&next_token=tok123');
    expect(req.request.method).toBe('GET');
    req.flush({ items: [{ event_id: '1', tool: 'devin', quantity: 1, cost_usd: 2, timestamp: '2026-12-01T00:00:00Z' }] });

    expect(count).toBe(1);
  });
});
