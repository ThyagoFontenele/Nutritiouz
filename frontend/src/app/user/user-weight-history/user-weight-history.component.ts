import { DatePipe } from '@angular/common';
import { ChangeDetectionStrategy, Component, OnInit, computed, inject, signal } from '@angular/core';
import { MatButtonModule } from '@angular/material/button';
import { MatCardModule } from '@angular/material/card';
import { MatDialog } from '@angular/material/dialog';
import { MatIconModule } from '@angular/material/icon';
import { MatListModule } from '@angular/material/list';
import { MatProgressSpinnerModule } from '@angular/material/progress-spinner';
import { Chart, ChartConfiguration, registerables } from 'chart.js';
import { BaseChartDirective } from 'ng2-charts';

import { AppContext } from '../../app-context';
import { NutritiouzToolbarComponent } from '../../shared/nutritiouz-toolbar/nutritiouz-toolbar.component';
import { SnackbarService } from '../../shared/snackbar.service';
import { formatWeight, formatWeightValue } from '../../shared/weight-format';
import { UserGoal } from '../user';
import { UserService } from '../user.service';
import { WeightEntry, WeightEntrySource } from '../weight-history';
import { WeightUpdateDialogComponent } from './weight-update-dialog/weight-update-dialog.component';

Chart.register(...registerables);

export interface WeightRow {
  entry: WeightEntry;
  /** Diferença para o registro anterior; null no primeiro. */
  delta: number | null;
}

type Trend = 'positive' | 'negative' | 'neutral';

const deltaFormat = new Intl.NumberFormat('pt-BR', { maximumFractionDigits: 1, signDisplay: 'exceptZero' });

function roundWeight(kg: number): number {
  return Math.round(kg * 10) / 10;
}

function formatDay(ms: number): string {
  return new Date(ms).toLocaleDateString('pt-BR', { day: '2-digit', month: '2-digit' });
}

@Component({
  selector: 'app-user-weight-history',
  imports: [
    DatePipe,
    MatButtonModule,
    MatCardModule,
    MatIconModule,
    MatListModule,
    MatProgressSpinnerModule,
    BaseChartDirective,
    NutritiouzToolbarComponent,
  ],
  templateUrl: './user-weight-history.component.html',
  styleUrl: './user-weight-history.component.scss',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class UserWeightHistoryComponent implements OnInit {
  readonly #app = inject(AppContext);
  readonly #userService = inject(UserService);
  readonly #snackbar = inject(SnackbarService);
  readonly #dialog = inject(MatDialog);

  readonly Source = WeightEntrySource;

  readonly loading = signal(false);
  readonly entries = signal<WeightEntry[]>([]);

  readonly firstEntry = computed<WeightEntry | null>(() => this.entries()[0] ?? null);
  readonly lastEntry = computed<WeightEntry | null>(() => this.entries().at(-1) ?? null);

  /** Sem histórico (conta anterior à migration, por exemplo), cai no peso do perfil. */
  readonly currentWeight = computed<number | null>(() =>
    this.lastEntry()?.weight ?? this.#app.user?.weight ?? null);

  readonly variation = computed<number | null>(() => {
    const first = this.firstEntry();
    const current = this.currentWeight();
    return first && current != null ? roundWeight(current - first.weight) : null;
  });

  /** Verde quando o peso anda na direção da meta; em "manter peso" fica neutro. */
  readonly variationTrend = computed<Trend>(() => {
    const variation = this.variation();
    const goal = this.#app.user?.goal;
    if (!variation || goal == null || goal === UserGoal.MaintainWeight) {
      return 'neutral';
    }
    const towardGoal = goal === UserGoal.LoseWeight ? variation < 0 : variation > 0;
    return towardGoal ? 'positive' : 'negative';
  });

  /** Só o peso inicial não forma curva: aí a página mostra o convite para registrar. */
  readonly hasUpdates = computed(() =>
    this.entries().some(entry => entry.source === WeightEntrySource.PatientUpdate));

  /** Mais recente primeiro, cada um com a variação em relação ao anterior. */
  readonly rows = computed<WeightRow[]>(() => {
    const entries = this.entries();
    return entries
      .map((entry, i) => ({
        entry,
        delta: i > 0 ? roundWeight(entry.weight - entries[i - 1].weight) : null,
      }))
      .reverse();
  });

  readonly chartData = computed<ChartConfiguration['data']>(() => ({
    datasets: [
      {
        type: 'line',
        label: 'Peso',
        data: this.entries().map(entry => ({ x: new Date(entry.createdAt).getTime(), y: entry.weight })),
        borderColor: 'rgba(59, 130, 246, 1)',
        backgroundColor: 'rgba(59, 130, 246, 1)',
        borderWidth: 2,
        pointRadius: 4,
        pointHoverRadius: 6,
        tension: 0.25,
        fill: false,
      },
    ],
  }));

  // Eixo x linear com timestamps: os pontos ficam espaçados pelo tempo real entre
  // os registros, sem precisar de um adapter de datas para o Chart.js.
  readonly chartOptions: ChartConfiguration['options'] = {
    responsive: true,
    maintainAspectRatio: false,
    plugins: {
      legend: { display: false },
      tooltip: {
        callbacks: {
          title: (items) => (items.length ? new Date(items[0].parsed.x ?? 0).toLocaleDateString('pt-BR') : ''),
          label: (item) => formatWeight(item.parsed.y ?? 0),
        },
      },
    },
    scales: {
      x: {
        type: 'linear',
        ticks: {
          callback: (value) => formatDay(Number(value)),
          autoSkip: true,
          maxRotation: 0,
          minRotation: 0,
          font: { size: 11 },
        },
      },
      y: {
        grace: '10%',
        ticks: {
          callback: (value) => formatWeightValue(Number(value)),
          font: { size: 11 },
        },
      },
    },
  };

  ngOnInit(): void {
    this.load();
  }

  load(): void {
    this.loading.set(true);

    this.#userService.getWeightHistory().subscribe({
      next: (history) => {
        this.entries.set(history.entries);
        this.loading.set(false);
      },
      error: () => {
        this.loading.set(false);
        this.#snackbar.open('Erro ao carregar o histórico de peso. Tente novamente mais tarde.', 'Tentar novamente')
          .onAction()
          .subscribe(() => this.load());
      },
    });
  }

  openUpdateDialog(): void {
    this.#dialog.open(WeightUpdateDialogComponent, { width: '360px', maxWidth: '95vw' })
      .afterClosed()
      .subscribe((user) => {
        if (user) {
          this.load();
        }
      });
  }

  weightValue(kg: number): string {
    return formatWeightValue(kg);
  }

  weight(kg: number): string {
    return formatWeight(kg);
  }

  delta(kg: number): string {
    return `${deltaFormat.format(kg)} kg`;
  }

  abs(value: number): number {
    return Math.abs(value);
  }
}
