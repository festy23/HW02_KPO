package console

import (
	"context"
	"errors"
	"fmt"
	"io"
	"sort"

	"github.com/google/uuid"

	"hw02_kpo/application/facades"
)

func (a *App) handleBankAccounts(ctx context.Context) {
	for {
		fmt.Println()
		fmt.Println("Счета:")
		fmt.Println("  1. Список счетов")
		fmt.Println("  2. Создать счёт")
		fmt.Println("  3. Обновить счёт")
		fmt.Println("  4. Удалить счёт")
		fmt.Println("  0. Назад")

		choice, err := a.readMenuChoice("Выберите действие", 0, 4)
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
			a.listBankAccounts(ctx)
		case 2:
			a.createBankAccount(ctx)
		case 3:
			a.updateBankAccount(ctx)
		case 4:
			a.deleteBankAccount(ctx)
		}
	}
}

func (a *App) listBankAccounts(ctx context.Context) {
	accounts, err := a.bank.ListBankAccounts(ctx)
	if err != nil {
		a.printError("не удалось получить список счетов", err)
		return
	}
	if len(accounts) == 0 {
		fmt.Println("Счета отсутствуют.")
		return
	}

	a.printBankAccounts(accounts)
}

func (a *App) createBankAccount(ctx context.Context) {
	name, err := a.readNonEmptyString("Название счёта")
	if a.cancelled(err) {
		return
	}
	if err != nil {
		a.printError("некорректный ввод", err)
		return
	}

	balance, err := a.readFloat("Начальный баланс", nil)
	if a.cancelled(err) {
		return
	}
	if err != nil {
		a.printError("некорректный баланс", err)
		return
	}

	account, err := a.bank.CreateBankAccount(ctx, uuid.New(), name, balance)
	if err != nil {
		a.printError("не удалось создать счёт", err)
		return
	}

	fmt.Printf("Счёт создан: %s — %s (%.2f)\n", account.ID, account.Name, account.Balance)
}

func (a *App) updateBankAccount(ctx context.Context) {
	accounts, err := a.bank.ListBankAccounts(ctx)
	if err != nil {
		a.printError("не удалось получить список счетов", err)
		return
	}
	if len(accounts) == 0 {
		fmt.Println("Счета отсутствуют.")
		return
	}

	a.printBankAccounts(accounts)

	id, err := a.readUUID("Введите ID счёта")
	if a.cancelled(err) {
		return
	}
	if err != nil {
		a.printError("некорректный идентификатор", err)
		return
	}

	account, err := a.bank.GetBankAccount(ctx, id)
	if err != nil {
		a.printError("не удалось найти счёт", err)
		return
	}

	name, err := a.readStringWithDefault("Название", account.Name)
	if a.cancelled(err) {
		return
	}
	if err != nil {
		a.printError("некорректный ввод", err)
		return
	}

	balance, err := a.readFloat("Баланс", &account.Balance)
	if a.cancelled(err) {
		return
	}
	if err != nil {
		a.printError("некорректный баланс", err)
		return
	}

	updated, err := a.bank.UpdateBankAccount(ctx, account.ID, name, balance)
	if err != nil {
		a.printError("не удалось обновить счёт", err)
		return
	}

	fmt.Printf("Счёт обновлён: %s — %s (%.2f)\n", updated.ID, updated.Name, updated.Balance)
}

func (a *App) deleteBankAccount(ctx context.Context) {
	accounts, err := a.bank.ListBankAccounts(ctx)
	if err != nil {
		a.printError("не удалось получить список счетов", err)
		return
	}
	if len(accounts) == 0 {
		fmt.Println("Счета отсутствуют.")
		return
	}

	a.printBankAccounts(accounts)

	id, err := a.readUUID("Введите ID счёта для удаления")
	if a.cancelled(err) {
		return
	}
	if err != nil {
		a.printError("некорректный идентификатор", err)
		return
	}

	if err := a.bank.DeleteBankAccount(ctx, id); err != nil {
		a.printError("не удалось удалить счёт", err)
		return
	}

	fmt.Println("Счёт удалён.")
}

func (a *App) handleReconciliation(ctx context.Context) {
	accounts, err := a.bank.ListBankAccounts(ctx)
	if err != nil {
		a.printError("не удалось получить список счетов", err)
		return
	}
	if len(accounts) == 0 {
		fmt.Println("Счета отсутствуют, сверять нечего.")
		return
	}

	fmt.Println()
	fmt.Println("Сверка баланса")
	a.printBankAccounts(accounts)

	id, err := a.readUUID("Введите ID счёта для сверки")
	if a.cancelled(err) {
		return
	}
	if err != nil {
		a.printError("некорректный идентификатор", err)
		return
	}

	if err := a.reconciliation.ReconcileBankAccountBalance(ctx, id); err != nil {
		a.printError("не удалось выполнить сверку", err)
		return
	}

	fmt.Println("Баланс успешно пересчитан.")
}

func (a *App) printBankAccounts(accounts []facades.BankAccount) {
	sort.Slice(accounts, func(i, j int) bool {
		return accounts[i].Name < accounts[j].Name
	})
	fmt.Println("ID\tНазвание\tБаланс")
	for _, account := range accounts {
		fmt.Printf("%s\t%s\t%.2f\n", account.ID, account.Name, account.Balance)
	}
}
