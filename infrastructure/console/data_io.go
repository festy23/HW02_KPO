package console

import (
	"context"
	"errors"
	"fmt"
	"io"
)

func (a *App) handleDataIO(ctx context.Context) {
	for {
		fmt.Println()
		fmt.Println("Импорт / экспорт:")
		fmt.Println("  1. Импорт данных")
		fmt.Println("  2. Экспорт данных")
		fmt.Println("  0. Назад")

		choice, err := a.readMenuChoice("Выберите действие", 0, 2)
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
			a.importData(ctx)
		case 2:
			a.exportData(ctx)
		}
	}
}

func (a *App) importData(ctx context.Context) {
	format, err := a.readFormat()
	if a.cancelled(err) {
		return
	}
	if err != nil {
		a.printError("некорректный формат", err)
		return
	}

	path, err := a.readNonEmptyString("Путь к файлу")
	if a.cancelled(err) {
		return
	}
	if err != nil {
		a.printError("некорректный путь", err)
		return
	}

	if err := a.dataIO.Import(ctx, format, path); err != nil {
		a.printError("не удалось импортировать данные", err)
		return
	}

	fmt.Println("Данные успешно импортированы.")
}

func (a *App) exportData(ctx context.Context) {
	format, err := a.readFormat()
	if a.cancelled(err) {
		return
	}
	if err != nil {
		a.printError("некорректный формат", err)
		return
	}

	path, err := a.readNonEmptyString("Путь для сохранения")
	if a.cancelled(err) {
		return
	}
	if err != nil {
		a.printError("некорректный путь", err)
		return
	}

	if err := a.dataIO.Export(ctx, format, path); err != nil {
		a.printError("не удалось экспортировать данные", err)
		return
	}

	fmt.Println("Данные успешно экспортированы.")
}
