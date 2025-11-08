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

func (a *App) handleCategories(ctx context.Context) {
	for {
		fmt.Println()
		fmt.Println("Категории:")
		fmt.Println("  1. Список категорий")
		fmt.Println("  2. Создать категорию")
		fmt.Println("  3. Обновить категорию")
		fmt.Println("  4. Удалить категорию")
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
			a.listCategories(ctx)
		case 2:
			a.createCategory(ctx)
		case 3:
			a.updateCategory(ctx)
		case 4:
			a.deleteCategory(ctx)
		}
	}
}

func (a *App) listCategories(ctx context.Context) {
	categories, err := a.categories.ListCategories(ctx)
	if err != nil {
		a.printError("не удалось получить список категорий", err)
		return
	}
	if len(categories) == 0 {
		fmt.Println("Категории отсутствуют.")
		return
	}

	a.printCategories(categories)
}

func (a *App) createCategory(ctx context.Context) {
	opType, err := a.readOperationType()
	if a.cancelled(err) {
		return
	}
	if err != nil {
		a.printError("некорректный тип операции", err)
		return
	}

	name, err := a.readNonEmptyString("Название категории")
	if a.cancelled(err) {
		return
	}
	if err != nil {
		a.printError("некорректный ввод", err)
		return
	}

	category, err := a.categories.CreateCategory(ctx, uuid.New(), opType, name)
	if err != nil {
		a.printError("не удалось создать категорию", err)
		return
	}

	fmt.Printf("Категория создана: %s — %s (%s)\n", category.ID, category.Name, category.Type)
}

func (a *App) updateCategory(ctx context.Context) {
	categories, err := a.categories.ListCategories(ctx)
	if err != nil {
		a.printError("не удалось получить категории", err)
		return
	}
	if len(categories) == 0 {
		fmt.Println("Категории отсутствуют.")
		return
	}

	a.printCategories(categories)

	id, err := a.readUUID("Введите ID категории")
	if a.cancelled(err) {
		return
	}
	if err != nil {
		a.printError("некорректный идентификатор", err)
		return
	}

	category, err := a.categories.GetCategory(ctx, id)
	if err != nil {
		a.printError("не удалось найти категорию", err)
		return
	}

	name, err := a.readStringWithDefault("Название", category.Name)
	if a.cancelled(err) {
		return
	}
	if err != nil {
		a.printError("некорректный ввод", err)
		return
	}

	opType, err := a.readOperationTypeWithDefault(category.Type)
	if a.cancelled(err) {
		return
	}
	if err != nil {
		a.printError("некорректный тип операции", err)
		return
	}

	updated, err := a.categories.UpdateCategory(ctx, category.ID, opType, name)
	if err != nil {
		a.printError("не удалось обновить категорию", err)
		return
	}

	fmt.Printf("Категория обновлена: %s — %s (%s)\n", updated.ID, updated.Name, updated.Type)
}

func (a *App) deleteCategory(ctx context.Context) {
	categories, err := a.categories.ListCategories(ctx)
	if err != nil {
		a.printError("не удалось получить категории", err)
		return
	}
	if len(categories) == 0 {
		fmt.Println("Категории отсутствуют.")
		return
	}

	a.printCategories(categories)

	id, err := a.readUUID("Введите ID категории для удаления")
	if a.cancelled(err) {
		return
	}
	if err != nil {
		a.printError("некорректный идентификатор", err)
		return
	}

	if err := a.categories.DeleteCategory(ctx, id); err != nil {
		a.printError("не удалось удалить категорию", err)
		return
	}

	fmt.Println("Категория удалена.")
}

func (a *App) printCategories(categories []facades.Category) {
	sort.Slice(categories, func(i, j int) bool {
		if categories[i].Type == categories[j].Type {
			return categories[i].Name < categories[j].Name
		}
		return categories[i].Type < categories[j].Type
	})
	fmt.Println("ID\tТип\tНазвание")
	for _, category := range categories {
		fmt.Printf("%s\t%s\t%s\n", category.ID, strings.ToUpper(string(category.Type)), category.Name)
	}
}
