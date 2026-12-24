import { HttpErrorResponse } from '@angular/common/http';
import { Component, DestroyRef, inject, signal } from '@angular/core';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';
import { FormControl, FormGroup, ReactiveFormsModule, Validators } from '@angular/forms';
import { catchError, forkJoin, map, of, Subject, switchMap, tap } from 'rxjs';
import { EventsList } from './events-list';
import { SummaryCards } from './summary-cards';
import { ToolBreakdown } from './tool-breakdown';
import { UsageApi } from './usage-api';
import { UsageState } from './usage.models';

export interface MonthOption {
  value: string;
  label: string;
}

const MONTH_NAMES = [
  'Janeiro',
  'Fevereiro',
  'Março',
  'Abril',
  'Maio',
  'Junho',
  'Julho',
  'Agosto',
  'Setembro',
  'Outubro',
  'Novembro',
  'Dezembro',
];

function buildMonthOptions(count = 12): MonthOption[] {
  const now = new Date();
  const year = now.getUTCFullYear();
  const month = now.getUTCMonth();
  const options: MonthOption[] = [];

  for (let i = 0; i < count; i++) {
    const d = new Date(Date.UTC(year, month - i, 1));
    const y = d.getUTCFullYear();
    const m = d.getUTCMonth();
    const value = `${y}-${String(m + 1).padStart(2, '0')}`;
    const label = `${MONTH_NAMES[m]} de ${y}`;
    options.push({ value, label });
  }
  return options;
}

/**
 * Guarda o estado e fala com a API. Os componentes filhos só recebem dados por input().
 */
@Component({
  selector: 'app-usage-page',
  imports: [ReactiveFormsModule, SummaryCards, ToolBreakdown, EventsList],
  templateUrl: './usage-page.html',
  styleUrl: './usage-page.css',
})
export class UsagePage {
  private readonly api = inject(UsageApi);
  private readonly destroyRef = inject(DestroyRef);
  private readonly search$ = new Subject<{ developerId: string; month: string }>();

  protected readonly developerOptions = ['dev-123', 'dev-456', 'dev-789'];
  protected readonly monthOptions = buildMonthOptions(12);

  protected readonly form = new FormGroup({
    developerId: new FormControl(this.developerOptions[0], {
      nonNullable: true,
      validators: [Validators.required],
    }),
    month: new FormControl(this.monthOptions[0].value, {
      nonNullable: true,
      validators: [Validators.required],
    }),
  });

  protected readonly state = signal<UsageState>({ status: 'idle' });
  private lastDeveloperId = '';

  constructor() {
    this.search$
      .pipe(
        tap(() => this.state.set({ status: 'loading' })),
        switchMap(({ developerId, month }) =>
          forkJoin({
            summary: this.api.getSummary(developerId, month),
            events: this.api.getEvents(developerId, 20),
          }).pipe(
            map(({ summary, events }): UsageState => {
              if (summary.total_events === 0) {
                return { status: 'empty' };
              }
              return {
                status: 'success',
                summary,
                events: events.items,
                nextToken: events.next_token,
                loadingMore: false,
              };
            }),
            catchError((err: unknown) => {
              if (err instanceof HttpErrorResponse && err.status === 404) {
                return of<UsageState>({ status: 'empty' });
              }
              return of<UsageState>({
                status: 'error',
                message: 'Não foi possível carregar o consumo. Tente novamente.',
              });
            }),
          ),
        ),
        takeUntilDestroyed(this.destroyRef),
      )
      .subscribe((next) => this.state.set(next));
  }

  protected onSearch(): void {
    const developerId = this.form.controls.developerId.value.trim();
    const month = this.form.controls.month.value;
    if (!developerId || !month) {
      return;
    }
    this.lastDeveloperId = developerId;
    this.search$.next({ developerId, month });
  }

  protected onLoadMore(): void {
    const current = this.state();
    if (current.status !== 'success' || !current.nextToken || current.loadingMore) {
      return;
    }
    this.state.set({ ...current, loadingMore: true });

    this.api
      .getEvents(this.lastDeveloperId, 20, current.nextToken)
      .pipe(takeUntilDestroyed(this.destroyRef))
      .subscribe({
        next: (page) => {
          const latest = this.state();
          if (latest.status !== 'success') {
            return;
          }
          this.state.set({
            ...latest,
            events: [...latest.events, ...page.items],
            nextToken: page.next_token,
            loadingMore: false,
          });
        },
        error: () => {
          const latest = this.state();
          if (latest.status === 'success') {
            this.state.set({ ...latest, loadingMore: false });
          }
        },
      });
  }
}
