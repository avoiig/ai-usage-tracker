import { HttpClient, HttpParams } from '@angular/common/http';
import { inject, Injectable } from '@angular/core';
import { Observable } from 'rxjs';
import { EventsPage, Summary } from './usage.models';

/**
 * Único lugar que conhece as URLs da API. O prefixo /api é resolvido pelo nginx no Docker
 * e pelo proxy.conf.json no `ng serve`; o navegador vê uma origem só, então não há CORS.
 */
@Injectable({ providedIn: 'root' })
export class UsageApi {
  private readonly http = inject(HttpClient);

  health(): Observable<{ status: string }> {
    return this.http.get<{ status: string }>('/api/health');
  }

  getSummary(developerId: string, month: string): Observable<Summary> {
    const id = encodeURIComponent(developerId);
    const params = new HttpParams().set('month', month);
    return this.http.get<Summary>(`/api/developers/${id}/summary`, { params });
  }

  getEvents(developerId: string, limit = 20, nextToken?: string): Observable<EventsPage> {
    const id = encodeURIComponent(developerId);
    let params = new HttpParams().set('limit', String(limit));
    if (nextToken) {
      params = params.set('next_token', nextToken);
    }
    return this.http.get<EventsPage>(`/api/developers/${id}/events`, { params });
  }
}
