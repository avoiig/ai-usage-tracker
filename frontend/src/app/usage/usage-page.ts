import { LowerCasePipe } from '@angular/common';
import { HttpErrorResponse } from '@angular/common/http';
import { Component, DestroyRef, inject, signal } from '@angular/core';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';
import { FormControl, FormGroup, ReactiveFormsModule, Validators } from '@angular/forms';
import { catchError, forkJoin, map, of, Subject, switchMap, takeUntil, tap } from 'rxjs';
import { EventsList } from './events-list';
import { SummaryCards } from './summary-cards';
import { ToolBreakdown } from './tool-breakdown';
import { UsageApi } from './usage-api';
import { UsageState } from './usage.models';

interface Search {
  developerId: string;
  month: string;
}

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

function monthOption(value: string): MonthOption {
  const [year, month] = value.split('-');
  return { value, label: `${MONTH_NAMES[Number(month) - 1]} de ${year}` };
}

function buildMonthOptions(count = 12): MonthOption[] {
  const now = new Date();
  const year = now.getUTCFullYear();
  const month = now.getUTCMonth();
  const options: MonthOption[] = [];

  for (let i = 0; i < count; i++) {
    const d = new Date(Date.UTC(year, month - i, 1));
    options.push(monthOption(d.toISOString().slice(0, 7)));
  }
  return options;
}

/**
 * Guarda o estado e fala com a API. Os componentes filhos só recebem dados por input().
 */
@Component({
  selector: 'app-usage-page',
  imports: [LowerCasePipe, ReactiveFormsModule, SummaryCards, ToolBreakdown, EventsList],
  templateUrl: './usage-page.html',
  styleUrl: './usage-page.css',
})
export class UsagePage {
  private readonly api = inject(UsageApi);
  private readonly destroyRef = inject(DestroyRef);
  private readonly search$ = new Subject<Search>();

  /** Sugestões do seed; o campo aceita qualquer developer_id. */
  protected readonly developerSuggestions = ['dev-123', 'dev-456', 'dev-789'];
  protected readonly monthOptions = signal(buildMonthOptions(12));

  protected readonly form = new FormGroup({
    developerId: new FormControl(this.developerSuggestions[0], {
      nonNullable: true,
      validators: [Validators.required],
    }),
    month: new FormControl(this.monthOptions()[0].value, {
      nonNullable: true,
      validators: [Validators.required],
    }),
  });

  protected readonly state = signal<UsageState>({ status: 'idle' });
  /** Busca que gerou o resultado na tela; o formulário pode já ter mudado. */
  protected readonly lastSearch = signal<Search | null>(null);

  constructor() {
    this.search$
      .pipe(
        tap((search) => {
          this.lastSearch.set(search);
          this.state.set({ status: 'loading' });
        }),
        switchMap(({ developerId, month }) =>
          forkJoin({
            summary: this.api.getSummary(developerId, month),
            events: this.api.getEvents(developerId, 20),
          }).pipe(
            map(({ summary, events }): UsageState => {
              if (summary.total_events === 0) {
                // A API devolve os eventos em UTC e do mais recente para o mais antigo.
                return { status: 'empty', latestMonth: events.items[0]?.timestamp.slice(0, 7) };
              }
              return {
                status: 'success',
                summary,
                events: events.items,
                nextToken: events.next_token,
                loadingMore: false,
                loadMoreFailed: false,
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
    this.search$.next({ developerId, month });
  }

  protected onRetry(): void {
    const search = this.lastSearch();
    if (search) {
      this.search$.next(search);
    }
  }

  protected monthLabel(month: string): string {
    return monthOption(month).label;
  }

  /** Repete a busca em outro mês, incluindo-o no seletor se for anterior aos 12 da lista. */
  protected onShowMonth(month: string): void {
    const search = this.lastSearch();
    if (!search) {
      return;
    }
    if (!this.monthOptions().some((opt) => opt.value === month)) {
      this.monthOptions.update((options) => [...options, monthOption(month)]);
    }
    this.form.setValue({ developerId: search.developerId, month });
    this.search$.next({ ...search, month });
  }

  protected onLoadMore(): void {
    const current = this.state();
    const search = this.lastSearch();
    if (!search || current.status !== 'success' || !current.nextToken || current.loadingMore) {
      return;
    }
    this.state.set({ ...current, loadingMore: true, loadMoreFailed: false });

    this.api
      .getEvents(search.developerId, 20, current.nextToken)
      // Uma busca nova cancela a página pendente, para não misturar eventos de duas pessoas.
      .pipe(takeUntil(this.search$), takeUntilDestroyed(this.destroyRef))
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
            this.state.set({ ...latest, loadingMore: false, loadMoreFailed: true });
          }
        },
      });
  }
}
