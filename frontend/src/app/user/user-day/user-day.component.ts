import { Component, OnInit, computed, inject, signal } from '@angular/core';
import { CommonModule } from '@angular/common';
import { MatButtonModule } from '@angular/material/button';
import { MatMenuModule } from '@angular/material/menu';
import { MatIconModule } from '@angular/material/icon';
import { MatCardModule } from '@angular/material/card';
import { MatDividerModule } from '@angular/material/divider';

import { CustomSpinnerComponent } from '../../shared/custom-spinner/custom-spinner.component';
import { UserMealService } from '../user-meal.service';
import { SnackbarService } from '../../shared/snackbar.service';
import { MatAccordion } from '@angular/material/expansion';
import { MatDialog } from '@angular/material/dialog';
import { UserMealFormComponent } from '../shared/user-meal-form/user-meal-form.component';
import { FoodPickerDialogComponent } from '../shared/food-picker-dialog/food-picker-dialog.component';
import { UserMealStore } from '../../shared/user-meal.store';
import { AppContext } from '../../app-context';
import { DatapickerChipComponent } from '../../shared/datapicker-chip/datapicker-chip.component';
import { MatProgressSpinnerModule } from '@angular/material/progress-spinner';
import { Router, RouterLink } from '@angular/router';
import { MealType, mealTypeLabel } from '../../shared/meal-type';
import { ConfirmationDialogComponent } from '../../shared/confirmation-dialog/confirmation-dialog.component';
import { NutritiouzToolbarComponent } from '../../shared/nutritiouz-toolbar/nutritiouz-toolbar.component';
import { LoginService } from '../../login/login.service';
import { FoodCardComponent } from '../../shared/food-card/food-card.component';
import { NutrientItemComponent } from '../../shared/nutrient-item/nutrient-item.component';
import { FoodCandidatesDialogComponent } from '../../shared/food-candidates-dialog/food-candidates-dialog.component';
import { FoodAiResultDialogComponent } from '../../shared/food-ai-result-dialog/food-ai-result-dialog.component';
import { AiService, FoodCalorieEquivResponse, FoodPhotoResponse, FoodReplaceResponse, FoodSuggestResponse, FoodSuggestion } from '../../shared/ai.service';
import { FoodBatchResultDialogComponent, FoodBatchResultDialogData, FoodBatchSource } from '../shared/food-batch-result-dialog/food-batch-result-dialog.component';
import { FoodTextDialogComponent, FoodTextDialogResult } from '../shared/food-text-dialog/food-text-dialog.component';
import { Observable } from 'rxjs';
import { MatSnackBarRef, TextOnlySnackBar } from '@angular/material/snack-bar';
import { HttpErrorResponse } from '@angular/common/http';
import { resizeImage } from '../../shared/image-resize';
import { Food } from '../../shared/food';
import { FoodReplaceDialogComponent, FoodReplaceDialogResult } from '../../shared/food-replace-dialog/food-replace-dialog.component';
import { FoodCalorieSwapDialogComponent, FoodCalorieSwapDialogResult } from '../../shared/food-calorie-swap-dialog/food-calorie-swap-dialog.component';
import { ChatNotificationService } from '../../shared/chat/chat-notification.service';
import { MealCardComponent } from '../../shared/meal-card/meal-card.component';
import { NutritionGoals, mealCalorieGoal } from '../../shared/nutrition-goals';
import { UserGoalsService } from '../user-goals.service';
import { UserMeal } from '../user-meal';
import { MealNote, mealNoteText } from '../../shared/meal-note';
import { MealNoteViewDialogComponent, MealNoteViewDialogData } from '../shared/meal-note-view-dialog/meal-note-view-dialog.component';
import { FoodSubstitutes } from '../../shared/food-substitution';
import { FoodSubstituteDialogComponent, FoodSubstituteDialogData } from '../shared/food-substitute-dialog/food-substitute-dialog.component';

/** Card exibido no dia: uma refeição registrada ou uma vazia que tem meta ou anotação. */
type MealCardView = Pick<UserMeal, 'id' | 'type' | 'label' | 'calories' | 'foods'>;

@Component({
  selector: 'app-user-day',
  imports: [
    CommonModule,
    MatIconModule,
    CustomSpinnerComponent,
    MatCardModule,
    MatAccordion,
    MatButtonModule,
    MatMenuModule,
    MatProgressSpinnerModule,
    MatDividerModule,
    DatapickerChipComponent,
    NutritiouzToolbarComponent,
    FoodCardComponent,
    NutrientItemComponent,
    MealCardComponent,
    RouterLink,
  ],
  templateUrl: './user-day.component.html',
  styleUrl: './user-day.component.scss',
  host: {
    '(document:keydown.escape)': 'closeAiMenu()',
  },
})
export class UserDayComponent implements OnInit {
  readonly #snackbar = inject(SnackbarService);
  readonly mealStore = inject(UserMealStore);
  readonly #app = inject(AppContext);
  readonly dialog = inject(MatDialog);
  readonly #router = inject(Router);
  readonly #loginService = inject(LoginService);
  readonly #userMealService = inject(UserMealService);
  readonly #aiService = inject(AiService);
  readonly #userGoalsService = inject(UserGoalsService);
  // Público: o template lê os signals para decidir o ícone e o badge.
  readonly chatNotification = inject(ChatNotificationService);

  readonly #caloriesBurned = this.#app.user!.caloriesBurned ?? 0;
  /** Metas do nutricionista; `null` enquanto carrega ou sem nutricionista. */
  readonly goals = signal<NutritionGoals | null>(null);
  /** A meta do nutricionista tem prioridade sobre a estimativa do paciente. */
  readonly dailyGoal = computed(() => this.goals()?.dailyCalories ?? this.#caloriesBurned);
  /** Como montar cada refeição, segundo o nutricionista; vazio sem nutricionista. */
  readonly mealNotes = signal<MealNote[]>([]);
  /** Substituições que o nutricionista liberou, por alimento; vazio sem nutricionista. */
  readonly foodSubstitutes = signal<FoodSubstitutes[]>([]);
  readonly #substitutesByFood = computed(
    () => new Map(this.foodSubstitutes().map(entry => [entry.foodId, entry.substitutes]))
  );

  /**
   * Refeições registradas mais as que têm meta ou anotação e ainda estão
   * vazias, para o paciente ver o que o nutricionista planejou. Uma por tipo,
   * em ordem.
   */
  readonly displayMeals = computed<MealCardView[]>(() => {
    const meals: MealCardView[] = [...this.mealStore.meals()];
    const plannedTypes = [
      ...(this.goals()?.meals ?? []).map(goal => goal.mealType),
      ...this.mealNotes().map(note => note.mealType),
    ];
    for (const type of plannedTypes) {
      if (!meals.some(meal => meal.type === type)) {
        meals.push({ type, label: mealTypeLabel(type), calories: 0, foods: [] });
      }
    }
    return meals.sort((a, b) => a.type - b.type);
  });
  readonly selectedDate = signal<string>(this.#app.today.toISOString().split('T')[0]);
  readonly isAnalyzingPhoto = signal(false);
  readonly isAiMenuOpen = signal(false);

  readonly isEditableDate = computed(() => {
    const today = this.#app.today.toISOString().split('T')[0];

    if (this.selectedDate() === today) {
      return true;
    }

    const yesterdayDate = new Date(this.#app.today);
    yesterdayDate.setDate(yesterdayDate.getDate() - 1);
    const yesterday = yesterdayDate.toISOString().split('T')[0];

    return this.selectedDate() === today || this.selectedDate() === yesterday;
  });
  
  toggleAiMenu(): void {
    this.isAiMenuOpen.update(open => !open);
  }

  closeAiMenu(): void {
    this.isAiMenuOpen.set(false);
  }

  goToProfile(): void {
    this.#router.navigate(['/profile']);
  }

  confirmLogout(): void {
    const dialogRef = this.dialog.open(ConfirmationDialogComponent, {
      data: {
        title: 'Sair',
        message: '<p>Tem certeza que deseja sair do aplicativo?</p>',
        confirmText: 'Sair',
        closeText: 'Cancelar',
      },
      width: '400px',
    });

    dialogRef.afterClosed().subscribe(confirmed => {
      if (!confirmed) {
        return;
      }

      this.#loginService.logout().subscribe(() => {
          this.#app.clearSession();
          setTimeout(() => {
            this.#router.navigate(['/auth/login']);
          }, 200);
        });
    });
  }

  ngOnInit(): void {
    this.loadMeals(this.selectedDate());
    this.loadGoals();
    this.loadMealNotes();
    this.loadFoodSubstitutes();
    // Esta é a tela inicial do paciente e a única com o badge, então recalcular
    // aqui cobre tanto abrir o app quanto voltar do chat.
    this.chatNotification.refresh();
  }

  /** Sem meta (ou se a busca falhar) o dia segue como antes, sem as metas. */
  loadGoals(): void {
    this.#userGoalsService.getMyGoals().subscribe({
      next: goals => this.goals.set(goals),
      error: () => this.goals.set(null),
    });
  }

  mealGoal(type: MealType): number | null {
    return mealCalorieGoal(this.goals(), type);
  }

  /** Sem anotação (ou se a busca falhar) os cards ficam sem o ícone. */
  loadMealNotes(): void {
    this.#userGoalsService.getMyMealNotes().subscribe({
      next: notes => this.mealNotes.set(notes),
      error: () => this.mealNotes.set([]),
    });
  }

  mealNote(type: MealType): string | null {
    return mealNoteText(this.mealNotes(), type);
  }

  /** Sem substituições (ou se a busca falhar) os alimentos ficam sem o botão. */
  loadFoodSubstitutes(): void {
    this.#userGoalsService.getMyFoodSubstitutes().subscribe({
      next: substitutes => this.foodSubstitutes.set(substitutes),
      error: () => this.foodSubstitutes.set([]),
    });
  }

  substitutesOf(foodId: number | undefined): Food[] {
    return foodId === undefined ? [] : this.#substitutesByFood().get(foodId) ?? [];
  }

  openSubstituteDialog(mealId: number, food: Food): void {
    this.dialog.open(FoodSubstituteDialogComponent, {
      width: '520px',
      maxWidth: '95vw',
      data: { mealId, food, substitutes: this.substitutesOf(food.id) } satisfies FoodSubstituteDialogData,
    });
  }

  /**
   * O ícone vive no header do card: o stopPropagation/preventDefault evita que
   * o clique também abra ou feche o card.
   */
  openMealNote(event: MouseEvent, mealLabel: string, notes: string): void {
    event.stopPropagation();
    event.preventDefault();
    this.dialog.open(MealNoteViewDialogComponent, {
      width: '480px',
      maxWidth: '95vw',
      data: { mealLabel, notes } satisfies MealNoteViewDialogData,
    });
  }

  loadMeals(day?: string): void {
    this.mealStore.setLoading(true);

    this.#userMealService.list(day).subscribe({
      next: meals => {
        this.mealStore.setMeals(meals);
      },
      error: () => {
        this.mealStore.setError('Erro ao carregar refeições');
        this.#snackbar.open('Erro ao carregar refeições. Tente novamente mais tarde.', 'Tentar novamente')
          .onAction()
          .subscribe(() => this.loadMeals(day));
      }
    });
  }

  openFoodDialog(selected?: Food): void {
    this.dialog.open(UserMealFormComponent, {
      data: {
        food: selected,
        day: this.selectedDate()
      }
    });
  }

  /**
   * Abre a seleção em lote de alimentos já cadastrados. Como o botão vive dentro
   * do header do card, o stopPropagation/preventDefault evita que o clique
   * também togglee o card — e o card.open() garante que ele fique aberto para o
   * usuário ver o resultado.
   */
  openFoodPickerForMeal(event: MouseEvent, mealType: MealType, card: MealCardComponent): void {
    event.stopPropagation();
    event.preventDefault();
    card.open();
    this.dialog.open(FoodPickerDialogComponent, {
      width: '520px',
      data: { mealType, day: this.selectedDate() }
    });
  }

  openFoodCandidatesDialog(): void {
    const dialogRef = this.dialog.open(FoodCandidatesDialogComponent, {
      width: '560px'
    });

    dialogRef.afterClosed().subscribe((foods?: string[]) => {
      if (!foods || foods.length === 0) {
        return;
      }

      const snackRef: MatSnackBarRef<TextOnlySnackBar> = this.#snackbar.open('Gerando sugestão com IA...', undefined, { duration: 0 });

      this.#aiService.suggestFood(foods).subscribe({
        next: response => {
          snackRef.dismiss();
          this.openSuggestResultDialog(response);
        },
        error: () => {
          snackRef.dismiss();
          this.#snackbar.open('Erro ao gerar sugestão. Tente novamente mais tarde.');
        }
      });
    });
  }

  onDateChange(date: string): void {
    this.selectedDate.set(date);
    this.loadMeals(date);
  }

  openReplaceFoodDialog(): void {
    const dialogRef = this.dialog.open(FoodReplaceDialogComponent, {
      data: {},
      width: '440px',
    });

    dialogRef.afterClosed().subscribe((result?: FoodReplaceDialogResult | null) => {
      if (!result) return;

      const snackRef: MatSnackBarRef<TextOnlySnackBar> = this.#snackbar.open('Buscando substituições com IA...', undefined, { duration: 0 });

      const food = result.food;
      this.#aiService.replaceFood({
        food: food
          ? { name: result.foodName, weight: food.weight, calories: food.calories, protein: food.protein, carbs: food.carbs, fats: food.fats }
          : { name: result.foodName },
        reason: result.reason ?? undefined,
      }).subscribe({
        next: response => {
          snackRef.dismiss();
          this.openReplaceResultDialog(response, result.foodName);
        },
        error: () => {
          snackRef.dismiss();
          this.#snackbar.open('Erro ao buscar substituições. Tente novamente mais tarde.');
        },
      });
    });
  }

  openCalorieSwapDialog(): void {
    const dialogRef = this.dialog.open(FoodCalorieSwapDialogComponent, {
      data: {},
      width: '500px',
    });

    dialogRef.afterClosed().subscribe((result?: FoodCalorieSwapDialogResult | null) => {
      if (!result) return;

      const snackRef: MatSnackBarRef<TextOnlySnackBar> = this.#snackbar.open('Calculando equivalência calórica com IA...', undefined, { duration: 0 });

      this.#aiService.calorieEquiv({
        source_food: {
          name: result.sourceName,
          weight_g: result.sourceWeight,
          calories: result.sourceCalories,
        },
        target_food: result.targetName,
      }).subscribe({
        next: response => {
          snackRef.dismiss();
          this.openCalorieEquivResultDialog(response, result.sourceName, result.targetName);
        },
        error: () => {
          snackRef.dismiss();
          this.#snackbar.open('Erro ao calcular equivalência. Tente novamente mais tarde.');
        },
      });
    });
  }

  /**
   * Envia a foto do prato para a IA e abre a revisão com cada alimento
   * separado. A refeição fica sem seleção de propósito: quem escolhe é o
   * usuário, na própria revisão.
   */
  async onPhotoSelected(event: Event): Promise<void> {
    const input = event.target as HTMLInputElement;
    const file = input.files?.[0];
    // Sem zerar, escolher o mesmo arquivo de novo não dispara o change.
    input.value = '';
    if (!file) return;

    this.isAnalyzingPhoto.set(true);

    let image: Blob;
    try {
      image = await resizeImage(file);
    } catch {
      this.isAnalyzingPhoto.set(false);
      this.#snackbar.open('Formato de imagem não suportado. Tente outra foto.');
      return;
    }

    const snackRef: MatSnackBarRef<TextOnlySnackBar> = this.#snackbar.open('Analisando foto com IA...', undefined, { duration: 0 });

    this.#aiService.analyzeFoodPhoto(image).subscribe({
      next: response => {
        snackRef.dismiss();
        this.isAnalyzingPhoto.set(false);
        this.#openPhotoResultDialog(image, response);
      },
      error: (e: HttpErrorResponse) => {
        snackRef.dismiss();
        this.isAnalyzingPhoto.set(false);
        // Esses status trazem uma mensagem para o usuário: foto sem alimento,
        // formato ou tamanho inválido.
        const message = [400, 413, 422].includes(e.status) && e.error?.message
          ? e.error.message
          : 'Erro ao analisar a foto. Tente novamente mais tarde.';
        this.#snackbar.open(message);
      },
    });
  }

  #openPhotoResultDialog(image: Blob, response: FoodPhotoResponse): void {
    // A foto reduzida (sempre JPEG) e não o arquivo original: HEIC, por
    // exemplo, nem sempre é exibível num <img>.
    const imageUrl = URL.createObjectURL(image);

    this.#openBatchResultDialog({ kind: 'photo', imageUrl }, response)
      .subscribe(() => URL.revokeObjectURL(imageUrl));
  }

  /**
   * Registro por texto (digitado ou ditado): a dialog já manda a descrição
   * para a IA; aqui só abrimos a mesma revisão da foto, com o texto no topo.
   */
  openTextDialog(): void {
    this.dialog.open(FoodTextDialogComponent, {
      width: '480px',
      maxWidth: '95vw',
      // Fechar por clique fora perderia o texto ou a gravação em andamento.
      disableClose: true,
    }).afterClosed().subscribe((result?: FoodTextDialogResult) => {
      if (!result) return;
      this.#openBatchResultDialog({ kind: 'text', text: result.text }, result.response);
    });
  }

  #openBatchResultDialog(source: FoodBatchSource, response: FoodPhotoResponse): Observable<boolean | undefined> {
    const data: FoodBatchResultDialogData = {
      source,
      explanation: response.explanation,
      day: this.selectedDate(),
      foods: response.foods.map(food => ({ id: 0, ...food, quantity: 1 })),
      aiDraftId: response.draftId,
    };

    return this.dialog.open(FoodBatchResultDialogComponent, {
      data,
      width: '560px',
      maxWidth: '95vw',
      // Fechar por clique fora ou Esc perderia as edições; só os botões fecham.
      disableClose: true,
    }).afterClosed();
  }

  private openSuggestResultDialog(response: FoodSuggestResponse): void {
    const dialogRef = this.dialog.open(FoodAiResultDialogComponent, {
      data: {
        title: 'Sugestão de alimento',
        explanation: response.explanation,
        items: [response.suggestion],
      },
      width: '450px'
    });

    dialogRef.afterClosed().subscribe((selected: FoodSuggestion | null) => {
      if (!selected) return;

      const replacementFood: Food = {
        id: 0,
        name: selected.name,
        weight: selected.weight,
        calories: selected.calories,
        protein: selected.protein,
        carbs: selected.carbs,
        fats: selected.fats,
        quantity: 1
      };

      this.openFoodDialog(replacementFood);
    });
  }

  private openReplaceResultDialog(response: FoodReplaceResponse, originalName: string): void {
    const dialogRef = this.dialog.open(FoodAiResultDialogComponent, {
      data: {
        title: `Substituir "${originalName}"`,
        explanation: response.explanation,
        items: response.substitutions,
        closeLabel: 'Fechar',
      },
      width: '480px',
    });

    dialogRef.afterClosed().subscribe((selected: FoodReplaceResponse['substitutions'][number] | null) => {
      if (!selected) return;

      // Registra o clique no histórico: o card ganha a marca "escolhido pelo
      // paciente" nas duas telas. Falha aqui não atrapalha o fluxo de adicionar.
      const index = response.substitutions.indexOf(selected);
      if (response.historyId && index >= 0) {
        this.#aiService.chooseReplacement(response.historyId, index).subscribe({ error: () => undefined });
      }

      const food: Food = {
        id: 0,
        name: selected.name,
        weight: selected.weight,
        calories: selected.calories,
        protein: selected.protein,
        carbs: selected.carbs,
        fats: selected.fats,
        quantity: 1,
      };

      this.openFoodDialog(food);
    });
  }

  private openCalorieEquivResultDialog(
    response: FoodCalorieEquivResponse,
    sourceName: string,
    targetName: string,
  ): void {
    const dialogRef = this.dialog.open(FoodAiResultDialogComponent, {
      data: {
        title: `Equivalente calórico: ${targetName}`,
        explanation: response.explanation,
        items: [response.result],
        closeLabel: 'Fechar',
      },
      width: '450px',
    });

    dialogRef.afterClosed().subscribe((selected: FoodCalorieEquivResponse['result'] | null) => {
      if (!selected) return;

      const food: Food = {
        id: 0,
        name: selected.name,
        weight: selected.weight,
        calories: selected.calories,
        protein: selected.protein,
        carbs: selected.carbs,
        fats: selected.fats,
        quantity: 1,
      };

      this.openFoodDialog(food);
    });
  }
}
