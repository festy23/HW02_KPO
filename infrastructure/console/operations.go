package console

import (
	"context"
	"errors"
	"fmt"
	"io"
	"sort"
	"strings"

	"github.com/google/uuid"

	"hw02_kpo/application/facades"
)

func (a *App) handleOperations(ctx context.Context) {
	for {
		fmt.Println()
		fmt.Println("Операции:")
		fmt.Println("  1. Список операций")
		fmt.Println("  2. Создать операцию")
		fmt.Println("  3. Обновить операцию")
		fmt.Println("  4. Удалить операцию")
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
			a.listOperations(ctx)
		case 2:
			a.createOperation(ctx)
		case 3:
			a.updateOperation(ctx)
		case 4:
			a.deleteOperation(ctx)
		}
	}
}

func (a *App) listOperations(ctx context.Context) {
	filter, err := a.readOperationFilter()
	if a.cancelled(err) {
		return
	}
	if err != nil {
		a.printError("некорректные фильтры", err)
		return
	}

	operations, err := a.operations.ListOperations(ctx, filter)
	if err != nil {
		a.printError("не удалось получить операции", err)
		return
	}
	if len(operations) == 0 {
		fmt.Println("Операции не найдены.")
		return
	}

	a.printOperations(operations)
}

func (a *App) createOperation(ctx context.Context) {
	accounts, err := a.bank.ListBankAccounts(ctx)
	if err != nil {
		a.printError("не удалось получить счета", err)
		return
	}
	categories, err := a.categories.ListCategories(ctx)
	if err != nil {
		a.printError("не удалось получить категории", err)
		return
	}
	if len(accounts) == 0 {
		fmt.Println("Нужно создать хотя бы один счёт перед добавлением операций.")
		return
	}
	if len(categories) == 0 {
		fmt.Println("Нужно создать хотя бы одну категорию перед добавлением операций.")
		return
	}

	fmt.Println("Доступные счета:")
	a.printBankAccounts(accounts)
	fmt.Println("Доступные категории:")
	a.printCategories(categories)

	opType, err := a.readOperationType()
	if a.cancelled(err) {
		return
	}
	if err != nil {
		a.printError("некорректный тип операции", err)
		return
	}

	accountID, err := a.readUUID("ID счёта")
	if a.cancelled(err) {
		return
	}
	if err != nil {
		a.printError("некорректный идентификатор счёта", err)
		return
	}
	categoryID, err := a.readUUID("ID категории")
	if a.cancelled(err) {
		return
	}
	if err != nil {
		a.printError("некорректный идентификатор категории", err)
		return
	}

	amount, err := a.readFloat("Сумма", nil)
	if a.cancelled(err) {
		return
	}
	if err != nil {
		a.printError("некорректная сумма", err)
		return
	}

	date, err := a.readDate("Дата (ГГГГ-ММ-ДД)", nil)
	if a.cancelled(err) {
		return
	}
	if err != nil {
		a.printError("некорректная дата", err)
		return
	}

	description, err := a.readString("Описание (можно оставить пустым)")
	if a.cancelled(err) {
		return
	}
	if err != nil {
		a.printError("некорректный ввод", err)
		return
	}

	operation, err := a.operations.CreateOperation(ctx, uuid.New(), opType, accountID, amount, date, description, categoryID)
	if err != nil {
		a.printError("не удалось создать операцию", err)
		return
	}

	fmt.Printf("Операция создана: %s — %s %s %.2f\n", operation.ID, operation.Date.Format("2006-01-02"), strings.ToUpper(string(operation.Type)), operation.Amount)
}

func (a *App) updateOperation(ctx context.Context) {
	operations, err := a.operations.ListOperations(ctx, facades.OperationFilter{})
	if err != nil {
		a.printError("не удалось получить операции", err)
		return
	}
	if len(operations) == 0 {
		fmt.Println("Операции отсутствуют.")
		return
	}

	a.printOperations(operations)

	id, err := a.readUUID("Введите ID операции")
	if a.cancelled(err) {
		return
	}
	if err != nil {
		a.printError("некорректный идентификатор", err)
		return
	}

	operation, err := a.operations.GetOperation(ctx, id)
	if err != nil {
		a.printError("не удалось найти операцию", err)
		return
	}

	opType, err := a.readOperationTypeWithDefault(operation.Type)
	if a.cancelled(err) {
		return
	}
	if err != nil {
		a.printError("некорректный тип операции", err)
		return
	}

	accountID, err := a.readUUIDWithDefault("ID счёта", operation.BankAccountID)
	if a.cancelled(err) {
		return
	}
	if err != nil {
		a.printError("некорректный ID счёта", err)
		return
	}

	categoryID, err := a.readUUIDWithDefault("ID категории", operation.CategoryID)
	if a.cancelled(err) {
		return
	}
	if err != nil {
		a.printError("некорректный ID категории", err)
		return
	}

	amount, err := a.readFloat("Сумма", &operation.Amount)
	if a.cancelled(err) {
		return
	}
	if err != nil {
		a.printError("некорректная сумма", err)
		return
	}

	date, err := a.readDate("Дата (ГГГГ-ММ-ДД)", &operation.Date)
	if a.cancelled(err) {
		return
	}
	if err != nil {
		a.printError("некорректная дата", err)
		return
	}

	description, err := a.readStringWithDefault("Описание", operation.Description)
	if a.cancelled(err) {
		return
	}
	if err != nil {
		a.printError("некорректный ввод", err)
		return
	}

	updated, err := a.operations.UpdateOperation(ctx, operation.ID, opType, accountID, amount, date, description, categoryID)
	if err != nil {
		a.printError("не удалось обновить операцию", err)
		return
	}

	fmt.Printf("Операция обновлена: %s — %s %.2f\n", updated.ID, updated.Date.Format("2006-01-02"), updated.Amount)
}

func (a *App) deleteOperation(ctx context.Context) {
	operations, err := a.operations.ListOperations(ctx, facades.OperationFilter{})
	if err != nil {
		a.printError("не удалось получить операции", err)
		return
	}
	if len(operations) == 0 {
		fmt.Println("Операции отсутствуют.")
		return
	}

	a.printOperations(operations)

	id, err := a.readUUID("Введите ID операции для удаления")
	if a.cancelled(err) {
		return
	}
	if err != nil {
		a.printError("некорректный идентификатор", err)
		return
	}

	if err := a.operations.DeleteOperation(ctx, id); err != nil {
		a.printError("не удалось удалить операцию", err)
		return
	}

	fmt.Println("Операция удалена.")
}

func (a *App) printOperations(operations []facades.Operation) {
	sort.Slice(operations, func(i, j int) bool {
		return operations[i].Date.Before(operations[j].Date)
	})
	fmt.Println("ID\tДата\tТип\tСчёт\tКатегория\tСумма\tОписание")
	for _, op := range operations {
		fmt.Printf(
			"%s\t%s\t%s\t%s\t%s\t%.2f\t%s\n",
			op.ID,
			op.Date.Format("2006-01-02"),
			strings.ToUpper(string(op.Type)),
			op.BankAccountID,
			op.CategoryID,
			op.Amount,
			op.Description,
		)
	}
}
