package console

import (
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"

	"hw02_kpo/application/facades"
)

func (a *App) readMenuChoice(prompt string, min, max int) (int, error) {
	for {
		input, err := a.readString(prompt)
		if err != nil {
			return 0, err
		}

		value, err := strconv.Atoi(input)
		if err != nil {
			fmt.Printf("Введите число от %d до %d.\n", min, max)
			continue
		}
		if value < min || value > max {
			fmt.Printf("Число должно быть от %d до %d.\n", min, max)
			continue
		}
		return value, nil
	}
}

func (a *App) readOperationFilter() (facades.OperationFilter, error) {
	filter := facades.OperationFilter{}

	useAccount, err := a.readYesNo("Фильтровать по счёту? (y/n)")
	if err != nil {
		return filter, err
	}
	if useAccount {
		id, err := a.readUUID("ID счёта")
		if err != nil {
			return filter, err
		}
		filter.BankAccountID = &id
	}

	useCategory, err := a.readYesNo("Фильтровать по категории? (y/n)")
	if err != nil {
		return filter, err
	}
	if useCategory {
		id, err := a.readUUID("ID категории")
		if err != nil {
			return filter, err
		}
		filter.CategoryID = &id
	}

	useType, err := a.readYesNo("Фильтровать по типу (доход/расход)? (y/n)")
	if err != nil {
		return filter, err
	}
	if useType {
		opType, err := a.readOperationType()
		if err != nil {
			return filter, err
		}
		filter.Type = &opType
	}

	useDates, err := a.readYesNo("Указать период дат? (y/n)")
	if err != nil {
		return filter, err
	}
	if useDates {
		from, err := a.readDate("Дата начала (ГГГГ-ММ-ДД)", nil)
		if err != nil {
			return filter, err
		}
		to, err := a.readDate("Дата окончания (ГГГГ-ММ-ДД)", nil)
		if err != nil {
			return filter, err
		}
		filter.DateFrom = &from
		filter.DateTo = &to
	}

	return filter, nil
}

func (a *App) readCashFlowPeriod() (facades.OperationFilter, error) {
	filter := facades.OperationFilter{}

	usePeriod, err := a.readYesNo("Ограничить период? (y/n)")
	if err != nil {
		return filter, err
	}
	if !usePeriod {
		return filter, nil
	}

	from, err := a.readDate("Дата начала (ГГГГ-ММ-ДД)", nil)
	if err != nil {
		return filter, err
	}
	to, err := a.readDate("Дата окончания (ГГГГ-ММ-ДД)", nil)
	if err != nil {
		return filter, err
	}

	filter.DateFrom = &from
	filter.DateTo = &to
	return filter, nil
}

func (a *App) readFormat() (string, error) {
	for {
		value, err := a.readString("Формат (json/csv/yaml)")
		if err != nil {
			return "", err
		}
		value = strings.ToLower(value)
		switch value {
		case "json", "csv", "yaml", "yml":
			return value, nil
		default:
			fmt.Println("Поддерживаются форматы: json, csv, yaml.")
		}
	}
}

func (a *App) readOperationType() (facades.OperationType, error) {
	for {
		fmt.Println("Выберите тип операции:")
		fmt.Println("  1. Доход")
		fmt.Println("  2. Расход")

		choice, err := a.readMenuChoice("Ваш выбор", 1, 2)
		if err != nil {
			return "", err
		}
		switch choice {
		case 1:
			return facades.OperationTypeIncome, nil
		case 2:
			return facades.OperationTypeExpense, nil
		}
	}
}

func (a *App) readOperationTypeWithDefault(current facades.OperationType) (facades.OperationType, error) {
	for {
		fmt.Printf("Тип операции [%s] (1 - доход, 2 - расход, Enter - оставить): ", strings.ToUpper(string(current)))
		line, err := a.reader.ReadString('\n')
		if err != nil {
			if errors.Is(err, io.EOF) && len(line) == 0 {
				return "", io.EOF
			}
			if len(line) == 0 {
				return "", err
			}
		}
		line = strings.TrimSpace(line)
		if line == "" {
			return current, nil
		}
		switch line {
		case "1":
			return facades.OperationTypeIncome, nil
		case "2":
			return facades.OperationTypeExpense, nil
		default:
			fmt.Println("Введите 1 или 2, либо оставьте пустым для сохранения текущего значения.")
		}
	}
}

func (a *App) readString(prompt string) (string, error) {
	fmt.Printf("%s: ", prompt)
	line, err := a.reader.ReadString('\n')
	if err != nil {
		if errors.Is(err, io.EOF) && len(line) == 0 {
			return "", io.EOF
		}
		if len(line) == 0 {
			return "", err
		}
	}
	return strings.TrimSpace(line), nil
}

func (a *App) readNonEmptyString(prompt string) (string, error) {
	for {
		value, err := a.readString(prompt)
		if err != nil {
			return "", err
		}
		if value == "" {
			fmt.Println("Значение не может быть пустым.")
			continue
		}
		return value, nil
	}
}

func (a *App) readStringWithDefault(prompt, current string) (string, error) {
	fmt.Printf("%s [%s]: ", prompt, current)
	line, err := a.reader.ReadString('\n')
	if err != nil {
		if errors.Is(err, io.EOF) && len(line) == 0 {
			return "", io.EOF
		}
		if len(line) == 0 {
			return "", err
		}
	}
	line = strings.TrimSpace(line)
	if line == "" {
		return current, nil
	}
	return line, nil
}

func (a *App) readFloat(prompt string, current *float64) (float64, error) {
	for {
		if current != nil {
			fmt.Printf("%s [%.2f]: ", prompt, *current)
		} else {
			fmt.Printf("%s: ", prompt)
		}
		line, err := a.reader.ReadString('\n')
		if err != nil {
			if errors.Is(err, io.EOF) && len(line) == 0 {
				return 0, io.EOF
			}
			if len(line) == 0 {
				return 0, err
			}
		}
		line = strings.TrimSpace(line)
		if line == "" && current != nil {
			return *current, nil
		}
		value, err := strconv.ParseFloat(line, 64)
		if err != nil {
			fmt.Println("Введите корректное число.")
			continue
		}
		return value, nil
	}
}

func (a *App) readUUID(prompt string) (uuid.UUID, error) {
	for {
		value, err := a.readString(prompt)
		if err != nil {
			return uuid.Nil, err
		}
		id, err := uuid.Parse(value)
		if err != nil {
			fmt.Println("Введите корректный UUID.")
			continue
		}
		return id, nil
	}
}

func (a *App) readUUIDWithDefault(prompt string, current uuid.UUID) (uuid.UUID, error) {
	fmt.Printf("%s [%s]: ", prompt, current)
	line, err := a.reader.ReadString('\n')
	if err != nil {
		if errors.Is(err, io.EOF) && len(line) == 0 {
			return uuid.Nil, io.EOF
		}
		if len(line) == 0 {
			return uuid.Nil, err
		}
	}
	line = strings.TrimSpace(line)
	if line == "" {
		return current, nil
	}
	id, err := uuid.Parse(line)
	if err != nil {
		fmt.Println("Введите корректный UUID.")
		return a.readUUIDWithDefault(prompt, current)
	}
	return id, nil
}

func (a *App) readDate(prompt string, current *time.Time) (time.Time, error) {
	layout := "2006-01-02"
	for {
		if current != nil {
			fmt.Printf("%s [%s]: ", prompt, current.Format(layout))
		} else {
			fmt.Printf("%s: ", prompt)
		}
		line, err := a.reader.ReadString('\n')
		if err != nil {
			if errors.Is(err, io.EOF) && len(line) == 0 {
				return time.Time{}, io.EOF
			}
			if len(line) == 0 {
				return time.Time{}, err
			}
		}
		line = strings.TrimSpace(line)
		if line == "" && current != nil {
			return *current, nil
		}
		date, err := time.Parse(layout, line)
		if err != nil {
			fmt.Println("Введите дату в формате ГГГГ-ММ-ДД.")
			continue
		}
		return date, nil
	}
}

func (a *App) readYesNo(prompt string) (bool, error) {
	for {
		value, err := a.readString(prompt)
		if err != nil {
			return false, err
		}
		value = strings.ToLower(value)
		switch value {
		case "y", "yes", "д", "да":
			return true, nil
		case "n", "no", "н", "нет":
			return false, nil
		default:
			fmt.Println("Введите 'y' или 'n'.")
		}
	}
}

func (a *App) printError(message string, err error) {
	fmt.Printf("%s: %v\n", message, err)
}

func (a *App) cancelled(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, io.EOF) {
		fmt.Println("Отмена ввода.")
		return true
	}
	return false
}
