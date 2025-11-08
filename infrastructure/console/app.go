package console

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"

	"hw02_kpo/application/facades"
	di "hw02_kpo/infrastructure/container"
)

type App struct {
	container      *di.Container
	bank           *facades.BankAccountFacade
	categories     *facades.CategoryFacade
	operations     *facades.OperationFacade
	analytics      *facades.AnalyticsFacade
	reconciliation *facades.ReconciliationFacade
	dataIO         *facades.DataIOFacade
	reader         *bufio.Reader
}

func NewApp(ctx context.Context) (*App, error) {
	container, err := di.New(ctx)
	if err != nil {
		return nil, err
	}

	return &App{
		container:      container,
		bank:           container.BankAccounts(),
		categories:     container.Categories(),
		operations:     container.Operations(),
		analytics:      container.Analytics(),
		reconciliation: container.Reconciliation(),
		dataIO:         container.DataIO(),
	}, nil
}

func (a *App) Close() error {
	if a == nil || a.container == nil {
		return nil
	}
	err := a.container.Close()
	a.container = nil
	return err
}

func (a *App) Run(ctx context.Context) {
	a.run(ctx)
}

func (a *App) RunInteractive(ctx context.Context) {
	a.run(ctx)
}

func (a *App) run(ctx context.Context) {
	a.reader = bufio.NewReader(os.Stdin)
	fmt.Println("Добро пожаловать в финансовый помощник!")

	for {
		fmt.Println()
		fmt.Println("Главное меню:")
		fmt.Println("  1. Счета")
		fmt.Println("  2. Категории")
		fmt.Println("  3. Операции")
		fmt.Println("  4. Аналитика")
		fmt.Println("  5. Импорт / экспорт данных")
		fmt.Println("  6. Сверка баланса счёта")
		fmt.Println("  0. Выход")

		choice, err := a.readMenuChoice("Выберите действие", 0, 6)
		if err != nil {
			switch {
			case errors.Is(err, io.EOF):
				fmt.Println("До встречи!")
				return
			case errors.Is(err, context.Canceled):
				fmt.Println("Контекст отменён, выходим...")
				return
			default:
				fmt.Printf("Ошибка ввода: %v\n", err)
				continue
			}
		}

		switch choice {
		case 0:
			fmt.Println("До встречи!")
			return
		case 1:
			a.handleBankAccounts(ctx)
		case 2:
			a.handleCategories(ctx)
		case 3:
			a.handleOperations(ctx)
		case 4:
			a.handleAnalytics(ctx)
		case 5:
			a.handleDataIO(ctx)
		case 6:
			a.handleReconciliation(ctx)
		}
	}
}
