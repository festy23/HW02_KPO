package console

import (
	"context"
	"errors"
	"fmt"
	"io"
	"sort"

	"github.com/google/uuid"
)

func (a *App) handleAnalytics(ctx context.Context) {
	for {
		fmt.Println()
		fmt.Println("Аналитика:")
		fmt.Println("  1. Отчёт по доходам и расходам")
		fmt.Println("  2. Ежемесячный отчёт по доходам и расходам")
		fmt.Println("  3. Расходы по категориям")
		fmt.Println("  0. Назад")

		choice, err := a.readMenuChoice("Выберите отчёт", 0, 3)
		if err != nil {
			if errors.Is(err, io.EOF) {
				fmt.Println("Возврат в предыдущее меню.")
				return
			}
			fmt.Printf("Ошибка ввода: %v\n", err)
			continue
		}

		switch choice {
		case 0:
			return
		case 1:
			a.showCashFlow(ctx)
		case 2:
			a.showMonthlyCashFlow(ctx)
		case 3:
			a.showSpendingByCategory(ctx)
		}
	}
}

func (a *App) showCashFlow(ctx context.Context) {
	filter, err := a.readCashFlowPeriod()
	if a.cancelled(err) {
		return
	}
	if err != nil {
		a.printError("некорректный период", err)
		return
	}

	summary, err := a.analytics.CalculateCashFlow(ctx, filter)
	if err != nil {
		a.printError("не удалось сформировать отчёт по доходам и расходам", err)
		return
	}

	fmt.Printf("Доходы: %.2f\n", summary.Income)
	fmt.Printf("Расходы: %.2f\n", summary.Expense)
	fmt.Printf("Разница: %.2f\n", summary.Income-summary.Expense)
}

func (a *App) showMonthlyCashFlow(ctx context.Context) {
	filter, err := a.readCashFlowPeriod()
	if a.cancelled(err) {
		return
	}
	if err != nil {
		a.printError("некорректный период", err)
		return
	}

	stats, err := a.analytics.MonthlyCashFlow(ctx, filter)
	if err != nil {
		a.printError("не удалось сформировать ежемесячный отчёт", err)
		return
	}
	if len(stats) == 0 {
		fmt.Println("Данные отсутствуют.")
		return
	}

	months := make([]string, 0, len(stats))
	for month := range stats {
		months = append(months, month)
	}
	sort.Strings(months)

	fmt.Println("Месяц\tДоход\tРасход\tРазница")
	for _, month := range months {
		summary := stats[month]
		balance := summary.Income - summary.Expense
		fmt.Printf("%s\t%.2f\t%.2f\t%.2f\n", month, summary.Income, summary.Expense, balance)
	}
}

func (a *App) showSpendingByCategory(ctx context.Context) {
	filter, err := a.readOperationFilter()
	if a.cancelled(err) {
		return
	}
	if err != nil {
		a.printError("некорректные фильтры", err)
		return
	}

	totals, err := a.analytics.SpendingByCategory(ctx, filter)
	if err != nil {
		a.printError("не удалось получить данные", err)
		return
	}
	if len(totals) == 0 {
		fmt.Println("Расходы не найдены для выбранных критериев.")
		return
	}

	categories, err := a.categories.ListCategories(ctx)
	if err != nil {
		a.printError("не удалось получить категории", err)
		return
	}

	names := map[uuid.UUID]string{}
	for _, category := range categories {
		names[category.ID] = category.Name
	}

	type item struct {
		id     uuid.UUID
		name   string
		amount float64
	}

	items := make([]item, 0, len(totals))
	for id, amount := range totals {
		name := names[id]
		if name == "" {
			name = id.String()
		}
		items = append(items, item{id: id, name: name, amount: amount})
	}

	sort.Slice(items, func(i, j int) bool {
		if items[i].amount == items[j].amount {
			return items[i].name < items[j].name
		}
		return items[i].amount > items[j].amount
	})

	fmt.Println("Категория\tСумма расходов")
	for _, item := range items {
		fmt.Printf("%s\t%.2f\n", item.name, item.amount)
	}
}
