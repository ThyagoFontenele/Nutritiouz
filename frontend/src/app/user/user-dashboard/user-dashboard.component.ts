import { BreakpointObserver } from '@angular/cdk/layout';
import { CommonModule } from '@angular/common';
import { Component, OnInit, computed, inject, signal } from '@angular/core';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';
import { MatButtonToggleModule } from '@angular/material/button-toggle';
import { MatCardModule } from '@angular/material/card';
import { MatIconModule } from '@angular/material/icon';
import { MatProgressSpinnerModule } from '@angular/material/progress-spinner';
import { ActivatedRoute } from '@angular/router';
import { Chart, ChartConfiguration, registerables } from 'chart.js';
import { BaseChartDirective } from 'ng2-charts';

import { AppContext } from '../../app-context';
import { NutritionistService } from '../../nutritionist/nutritionist.service';
import { NutritiouzToolbarComponent } from '../../shared/nutritiouz-toolbar/nutritiouz-toolbar.component';
import { SnackbarService } from '../../shared/snackbar.service';
import { UserMealService } from '../user-meal.service';
import { UserGoalsService } from '../user-goals.service';
import { DayTotals } from './day-totals';

Chart.register(...registerables);

type RangePreset = 7 | 30;

@Component({
  selector: 'app-user-dashboard',
  imports: [
    CommonModule,
    MatButtonToggleModule,
    MatCardModule,
    MatIconModule,
    MatProgressSpinnerModule,
    BaseChartDirective,
    NutritiouzToolbarComponent,
  ],
  templateUrl: './user-dashboard.component.html',
  styleUrl: './user-dashboard.component.scss',
})
/**
 * Consumo calórico por período. A mesma tela serve ao paciente (rota
 * `/consumo-calorico`, dados do usuário logado) e ao nutricionista (rota
 * `/nutritionist/patients/:id/meals/consumo-calorico`, com `patientOfNutritionist`
 * no `data`, dados do paciente pelo `:id`).
 */
export class UserDashboardComponent implements OnInit {
  readonly #app = inject(AppContext);
  readonly #route = inject(ActivatedRoute);
  readonly #userMealService = inject(UserMealService);
  readonly #nutritionistService = inject(NutritionistService);
  readonly #snackbar = inject(SnackbarService);
  readonly #breakpointObserver = inject(BreakpointObserver);
  readonly #userGoalsService = inject(UserGoalsService);

  /** Nutricionista vendo um paciente, e não o usuário vendo a si mesmo. */
  readonly forPatient = this.#route.snapshot.data['patientOfNutritionist'] === true;
  readonly #patientId = Number(this.#route.snapshot.paramMap.get('id'));
  readonly patientName = signal<string>('');
  readonly #patientCaloriesBurned = signal(0);

  /** Meta do nutricionista quando existe; senão, a estimativa do paciente. */
  readonly #nutritionistGoal = signal<number | null>(null);
  readonly dailyGoal = computed(() => this.#nutritionistGoal()
    ?? (this.forPatient ? this.#patientCaloriesBurned() : this.#app.user?.caloriesBurned)
    ?? 0);

  readonly preset = signal<RangePreset>(7);
  readonly loading = signal(false);
  readonly daysRaw = signal<DayTotals[]>([]);

  /** Only render the chart on wider screens — keeps Chart.js out of the DOM below 800px. */
  readonly showChart = signal(false);

  constructor() {
    this.#breakpointObserver
      .observe('(min-width: 800px)')
      .pipe(takeUntilDestroyed())
      .subscribe(state => this.showChart.set(state.matches));
  }

  readonly days = computed<DayTotals[]>(() => {
    const raw = new Map(this.daysRaw().map(d => [d.day, d]));
    const out: DayTotals[] = [];
    const today = new Date(this.#app.today);
    for (let i = this.preset() - 1; i >= 0; i--) {
      const d = new Date(today);
      d.setDate(d.getDate() - i);
      const key = d.toISOString().split('T')[0];
      out.push(raw.get(key) ?? { day: key, calories: 0, protein: 0, carbs: 0, fats: 0 });
    }
    return out;
  });

  readonly totalCalories = computed(() => this.days().reduce((s, d) => s + d.calories, 0));
  readonly totalProtein = computed(() => this.days().reduce((s, d) => s + d.protein, 0));
  readonly totalCarbs = computed(() => this.days().reduce((s, d) => s + d.carbs, 0));
  readonly totalFats = computed(() => this.days().reduce((s, d) => s + d.fats, 0));
  readonly daysWithMeals = computed(() => this.days().filter(d => d.calories > 0).length);
  readonly avgCalories = computed(() => {
    const n = this.daysWithMeals();
    return n > 0 ? Math.round(this.totalCalories() / n) : 0;
  });

  readonly avgDailyBalance = computed(() => {
    const goal = this.dailyGoal();
    const n = this.daysWithMeals();
    if (goal <= 0 || n === 0) {
      return 0;
    }
    const totalBalance = this.days()
      .filter(d => d.calories > 0)
      .reduce((sum, d) => sum + (goal - d.calories), 0);
    return Math.round(totalBalance / n);
  });

  readonly chartData = computed<ChartConfiguration['data']>(() => {
    const days = this.days();
    const goal = this.dailyGoal();
    const datasets: ChartConfiguration['data']['datasets'] = [
      {
        type: 'bar',
        label: 'Calorias',
        data: days.map(d => d.calories),
        backgroundColor: days.map(d => goal > 0 && d.calories > goal
          ? 'rgba(220, 38, 38, 0.6)'
          : 'rgba(59, 130, 246, 0.6)'),
        borderColor: days.map(d => goal > 0 && d.calories > goal
          ? 'rgba(220, 38, 38, 1)'
          : 'rgba(59, 130, 246, 1)'),
        borderWidth: 1,
        borderRadius: 4,
      },
    ];

    if (goal > 0) {
      datasets.push({
        type: 'line',
        label: 'Limite',
        data: days.map(() => goal),
        borderColor: 'rgba(220, 38, 38, 0.9)',
        borderWidth: 2,
        borderDash: [6, 4],
        pointRadius: 0,
        fill: false,
        tension: 0,
      });
    }

    return {
      labels: days.map(d => this.#formatLabel(d.day)),
      datasets,
    };
  });

  readonly chartOptions = computed<ChartConfiguration['options']>(() => ({
    responsive: true,
    maintainAspectRatio: false,
    plugins: {
      legend: { display: false },
      tooltip: {
        callbacks: {
          label: (item) => `${item.dataset.label}: ${item.parsed.y} kcal`,
        },
      },
    },
    scales: {
      x: {
        ticks: {
          autoSkip: true,
          maxRotation: 0,
          minRotation: 0,
          font: { size: 11 },
        },
      },
      y: {
        beginAtZero: true,
        ticks: { precision: 0, font: { size: 11 } },
      },
    },
  }));

  ngOnInit(): void {
    this.load();

    if (this.forPatient) {
      this.#nutritionistService.getPatient(this.#patientId).subscribe({
        next: patient => {
          this.patientName.set(patient.name ?? '');
          this.#patientCaloriesBurned.set(patient.caloriesBurned ?? 0);
        },
        error: () => this.#snackbar.open('Erro ao carregar dados do paciente.'),
      });
      this.#nutritionistService.getPatientGoals(this.#patientId).subscribe({
        next: goals => this.#nutritionistGoal.set(goals.dailyCalories),
        error: () => this.#nutritionistGoal.set(null),
      });
      return;
    }

    this.#userGoalsService.getMyGoals().subscribe({
      next: goals => this.#nutritionistGoal.set(goals.dailyCalories),
      error: () => this.#nutritionistGoal.set(null),
    });
  }

  abs(value: number): number {
    return Math.abs(value);
  }

  onPresetChange(value: RangePreset): void {
    this.preset.set(value);
    this.load();
  }

  load(): void {
    this.loading.set(true);

    const today = new Date(this.#app.today);
    const from = new Date(today);
    from.setDate(from.getDate() - (this.preset() - 1));

    const fromStr = from.toISOString().split('T')[0];
    const toStr = today.toISOString().split('T')[0];

    const range$ = this.forPatient
      ? this.#nutritionistService.getPatientMealRange(this.#patientId, fromStr, toStr)
      : this.#userMealService.getRange(fromStr, toStr);

    range$.subscribe({
      next: (rows) => {
        this.daysRaw.set(rows);
        this.loading.set(false);
      },
      error: () => {
        this.loading.set(false);
        this.#snackbar.open('Erro ao carregar o consumo calórico. Tente novamente mais tarde.', 'Tentar novamente')
          .onAction()
          .subscribe(() => this.load());
      },
    });
  }

  #formatLabel(day: string): string {
    const [, m, d] = day.split('-');
    return `${d}/${m}`;
  }
}
