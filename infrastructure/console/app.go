package console

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"

	"hw02_kpo/application/usecases"
	"hw02_kpo/domain/enums"
	"hw02_kpo/domain/repositories"
	"hw02_kpo/infrastructure/commands"
)

type App struct {
	registry *commands.Registry
}

func NewApp(registry *commands.Registry) *App {
	return &App{
		registry: registry,
	}
}

func (a *App) Run(ctx context.Context, args []string) error {
	if len(args) == 0 {
		a.printUsage()
		return fmt.Errorf("command required")
	}

	commandName := args[0]
	parameters := args[1:]

	var executed usecases.Command
	err := a.registry.Invoke(ctx, commandName, func(cmd usecases.Command) error {
		executed = cmd
		return a.configureCommand(cmd, parameters)
	})
	if err != nil {
		return err
	}

	return a.printResult(executed)
}

func (a *App) configureCommand(cmd usecases.Command, args []string) error {
	switch c := cmd.(type) {
	case *usecases.CreateBankAccountCommand:
		if len(args) < 2 {
			return errors.New("usage: create-bank-account <name> <balance>")
		}
		balance, err := parseFloat(args[1])
		if err != nil {
			return err
		}
		c.ID = uuid.New()
		c.AccountName = args[0]
		c.Balance = balance
	case *usecases.CreateCategoryCommand:
		if len(args) < 2 {
			return errors.New("usage: create-category <type> <name>")
		}
		opType, err := parseOperationType(args[0])
		if err != nil {
			return err
		}
		c.ID = uuid.New()
		c.Type = opType
		c.CategoryName = args[1]
	case *usecases.CreateOperationCommand:
		if len(args) < 6 {
			return errors.New("usage: create-operation <type> <bankAccountID> <amount> <date YYYY-MM-DD> <categoryID> <description>")
		}
		opType, err := parseOperationType(args[0])
		if err != nil {
			return err
		}

		accountID, err := uuid.Parse(args[1])
		if err != nil {
			return fmt.Errorf("invalid bank account id: %w", err)
		}

		amount, err := parseFloat(args[2])
		if err != nil {
			return err
		}

		date, err := time.Parse("2006-01-02", args[3])
		if err != nil {
			return fmt.Errorf("invalid date (use YYYY-MM-DD): %w", err)
		}

		categoryID, err := uuid.Parse(args[4])
		if err != nil {
			return fmt.Errorf("invalid category id: %w", err)
		}

		description := strings.Join(args[5:], " ")

		c.ID = uuid.New()
		c.Type = opType
		c.BankAccountID = accountID
		c.Amount = amount
		c.Date = date
		c.CategoryID = categoryID
		c.Description = description
	case *usecases.ListOperationsCommand:
		filter, err := parseOperationFilter(args)
		if err != nil {
			return err
		}
		c.Filter = filter
	case *usecases.CalculateCashFlowCommand:
		filter, err := parseCashFlowFilter(args)
		if err != nil {
			return err
		}
		c.Filter = filter
	case *usecases.SpendingByCategoryCommand:
		filter, err := parseOperationFilter(args)
		if err != nil {
			return err
		}
		c.Filter = filter
	case *usecases.MonthlyCashFlowCommand:
		filter, err := parseCashFlowFilter(args)
		if err != nil {
			return err
		}
		c.Filter = filter
	case *usecases.ReconcileBankAccountBalanceCommand:
		if len(args) != 1 {
			return errors.New("usage: reconcile-bank-account <bankAccountID>")
		}
		id, err := uuid.Parse(args[0])
		if err != nil {
			return fmt.Errorf("invalid bank account id: %w", err)
		}
		c.ID = id
	case *usecases.ImportDataCommand:
		if len(args) != 2 {
			return errors.New("usage: import-data <format> <path>")
		}
		c.Format = strings.ToLower(args[0])
		c.Path = args[1]
	case *usecases.ExportDataCommand:
		if len(args) != 2 {
			return errors.New("usage: export-data <format> <path>")
		}
		c.Format = strings.ToLower(args[0])
		c.Path = args[1]
	case *usecases.ListBankAccountsCommand, *usecases.ListCategoriesCommand:
		if len(args) != 0 {
			return errors.New("this command does not accept arguments")
		}
	default:
	}
	return nil
}

func (a *App) printResult(cmd usecases.Command) error {
	switch c := cmd.(type) {
	case *usecases.CreateBankAccountCommand:
		fmt.Printf("Bank account created: %s (%s) balance=%.2f\n", c.Result.ID, c.Result.Name, c.Result.Balance)
	case *usecases.ListBankAccountsCommand:
		if len(c.Result) == 0 {
			fmt.Println("No bank accounts found")
			return nil
		}
		for _, account := range c.Result {
			fmt.Printf("%s\t%s\t%.2f\n", account.ID, account.Name, account.Balance)
		}
	case *usecases.CreateCategoryCommand:
		fmt.Printf("Category created: %s (%s) type=%s\n", c.Result.ID, c.Result.Name, c.Result.Type)
	case *usecases.ListCategoriesCommand:
		if len(c.Result) == 0 {
			fmt.Println("No categories found")
			return nil
		}
		for _, category := range c.Result {
			fmt.Printf("%s\t%s\t%s\n", category.ID, category.Type, category.Name)
		}
	case *usecases.CreateOperationCommand:
		fmt.Printf("Operation created: %s amount=%.2f type=%s account=%s category=%s\n",
			c.Result.ID, c.Result.Amount, c.Result.Type, c.Result.BankAccountID, c.Result.CategoryID)
	case *usecases.ListOperationsCommand:
		if len(c.Result) == 0 {
			fmt.Println("No operations found")
			return nil
		}
		for _, op := range c.Result {
			fmt.Printf("%s\t%s\t%s\t%.2f\t%s\t%s\n",
				op.ID,
				op.Type,
				op.BankAccountID,
				op.Amount,
				op.Date.Format("2006-01-02"),
				op.Description)
		}
	case *usecases.CalculateCashFlowCommand:
		fmt.Printf("Cash flow: income=%.2f expense=%.2f balance=%.2f\n",
			c.Result.Income, c.Result.Expense, c.Result.Income-c.Result.Expense)
	case *usecases.SpendingByCategoryCommand:
		if len(c.Result) == 0 {
			fmt.Println("No expenses found for provided filter")
			return nil
		}
		for _, item := range c.Result {
			name := item.Name
			if name == "" {
				name = item.ID.String()
			}
			fmt.Printf("%s\t%.2f\n", name, item.Amount)
		}
	case *usecases.MonthlyCashFlowCommand:
		if len(c.Result) == 0 {
			fmt.Println("No operations found for provided period")
			return nil
		}
		for _, month := range c.Result {
			balance := month.Income - month.Expense
			fmt.Printf("%s\tincome=%.2f expense=%.2f balance=%.2f\n",
				month.Month, month.Income, month.Expense, balance)
		}
	case *usecases.ReconcileBankAccountBalanceCommand:
		fmt.Println("Bank account balance reconciled")
	case *usecases.ImportDataCommand:
		fmt.Println("Data imported successfully")
	case *usecases.ExportDataCommand:
		fmt.Println("Data exported successfully")
	default:
	}
	return nil
}

func (a *App) printUsage() {
	fmt.Println("Usage: go run ./cmd/main.go <command> [arguments]")
	fmt.Println()
	fmt.Println("Available commands:")
	for _, name := range a.registry.Names() {
		fmt.Printf("  %s\n", name)
	}
	fmt.Println()
}

func parseFloat(raw string) (float64, error) {
	value, err := strconv.ParseFloat(raw, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid number %q: %w", raw, err)
	}
	return value, nil
}

func parseOperationType(raw string) (enums.OperationType, error) {
	switch strings.ToLower(raw) {
	case string(enums.OperationTypeIncome):
		return enums.OperationTypeIncome, nil
	case string(enums.OperationTypeExpense):
		return enums.OperationTypeExpense, nil
	default:
		return "", fmt.Errorf("unknown operation type %q", raw)
	}
}

func parseOperationFilter(args []string) (repositories.OperationFilter, error) {
	filter := repositories.OperationFilter{}
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--account":
			i++
			if i >= len(args) {
				return filter, errors.New("--account requires a value")
			}
			id, err := uuid.Parse(args[i])
			if err != nil {
				return filter, fmt.Errorf("invalid account id: %w", err)
			}
			filter.BankAccountID = &id
		case "--category":
			i++
			if i >= len(args) {
				return filter, errors.New("--category requires a value")
			}
			id, err := uuid.Parse(args[i])
			if err != nil {
				return filter, fmt.Errorf("invalid category id: %w", err)
			}
			filter.CategoryID = &id
		case "--type":
			i++
			if i >= len(args) {
				return filter, errors.New("--type requires a value")
			}
			opType, err := parseOperationType(args[i])
			if err != nil {
				return filter, err
			}
			filter.Type = &opType
		case "--from":
			i++
			if i >= len(args) {
				return filter, errors.New("--from requires a value")
			}
			date, err := time.Parse("2006-01-02", args[i])
			if err != nil {
				return filter, fmt.Errorf("invalid --from date: %w", err)
			}
			filter.DateFrom = &date
		case "--to":
			i++
			if i >= len(args) {
				return filter, errors.New("--to requires a value")
			}
			date, err := time.Parse("2006-01-02", args[i])
			if err != nil {
				return filter, fmt.Errorf("invalid --to date: %w", err)
			}
			filter.DateTo = &date
		default:
			return filter, fmt.Errorf("unknown argument %q", args[i])
		}
	}
	return filter, nil
}

func parseCashFlowFilter(args []string) (repositories.OperationFilter, error) {
	filter := repositories.OperationFilter{}
	if len(args) > 2 || len(args) == 1 {
		return filter, errors.New("usage: calculate-cash-flow [<from YYYY-MM-DD> <to YYYY-MM-DD>]")
	}

	if len(args) == 2 {
		from, err := time.Parse("2006-01-02", args[0])
		if err != nil {
			return filter, fmt.Errorf("invalid from date: %w", err)
		}
		to, err := time.Parse("2006-01-02", args[1])
		if err != nil {
			return filter, fmt.Errorf("invalid to date: %w", err)
		}
		filter.DateFrom = &from
		filter.DateTo = &to
	}
	return filter, nil
}
