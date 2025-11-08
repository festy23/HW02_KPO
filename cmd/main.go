package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"
	"strconv"

	"hw02_kpo/application/facades"
	"hw02_kpo/application/usecases"
	"hw02_kpo/domain/enums"
	"hw02_kpo/domain/factories"
	"hw02_kpo/domain/repositories"
	infraCommands "hw02_kpo/infrastructure/commands"
	sqliterepos "hw02_kpo/infrastructure/repositories/sqlite"
	sqlitestorage "hw02_kpo/infrastructure/storage/sqlite"
)

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	commandName := os.Args[1]
	args := os.Args[2:]

	ctx := context.Background()

	db, cleanup, err := setupDatabase(ctx)
	if err != nil {
		log.Fatalf("database setup failed: %v", err)
	}
	defer cleanup()

	bankRepo := sqliterepos.NewBankAccountRepository(db)
	categoryRepo := sqliterepos.NewCategoryRepository(db)
	operationRepo := sqliterepos.NewOperationRepository(db)

	bankFacade := facades.NewBankAccountFacade(bankRepo, factories.BankAccountFactory{})
	categoryFacade := facades.NewCategoryFacade(categoryRepo, factories.CategoryFactory{})
	operationFacade := facades.NewOperationFacade(operationRepo, factories.OperationFactory{})
	analyticsFacade := facades.NewAnalyticsFacade(operationRepo)

	registry := infraCommands.NewRegistry(usecases.StdoutMetricsRecorder{})
	registerCommands(registry, bankFacade, categoryFacade, operationFacade, analyticsFacade)

	var executed usecases.Command
	if err := registry.Invoke(ctx, commandName, func(cmd usecases.Command) error {
		executed = cmd
		return configureCommand(cmd, args)
	}); err != nil {
		log.Fatalf("command execution failed: %v", err)
	}

	if err := printResult(executed); err != nil {
		log.Fatalf("could not print result: %v", err)
	}
}

func setupDatabase(ctx context.Context) (*sql.DB, func(), error) {
	root := "data"
	if err := os.MkdirAll(root, 0o755); err != nil {
		return nil, nil, err
	}

	dbPath := filepath.Join(root, "hw02.db")
	db, err := sqlitestorage.Open(dbPath)
	if err != nil {
		return nil, nil, err
	}

	cleanup := func() {
		if err := db.Close(); err != nil {
			log.Printf("error closing database: %v", err)
		}
	}

	if err := sqlitestorage.ApplyMigrations(ctx, db, "migrations"); err != nil {
		cleanup()
		return nil, nil, err
	}

	return db, cleanup, nil
}

func registerCommands(
	registry *infraCommands.Registry,
	bankFacade *facades.BankAccountFacade,
	categoryFacade *facades.CategoryFacade,
	operationFacade *facades.OperationFacade,
	analyticsFacade *facades.AnalyticsFacade,
) {
	registry.MustRegister("create-bank-account", func() usecases.Command {
		return &usecases.CreateBankAccountCommand{Facade: bankFacade}
	})
	registry.MustRegister("list-bank-accounts", func() usecases.Command {
		return &usecases.ListBankAccountsCommand{Facade: bankFacade}
	})
	registry.MustRegister("create-category", func() usecases.Command {
		return &usecases.CreateCategoryCommand{Facade: categoryFacade}
	})
	registry.MustRegister("list-categories", func() usecases.Command {
		return &usecases.ListCategoriesCommand{Facade: categoryFacade}
	})
	registry.MustRegister("create-operation", func() usecases.Command {
		return &usecases.CreateOperationCommand{Facade: operationFacade}
	})
	registry.MustRegister("list-operations", func() usecases.Command {
		return &usecases.ListOperationsCommand{Facade: operationFacade}
	})
	registry.MustRegister("calculate-cash-flow", func() usecases.Command {
		return &usecases.CalculateCashFlowCommand{Facade: analyticsFacade}
	})
}

func configureCommand(cmd usecases.Command, args []string) error {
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
	case *usecases.ListBankAccountsCommand, *usecases.ListCategoriesCommand:
		if len(args) != 0 {
			return errors.New("this command does not accept arguments")
		}
	default:
		return nil
	}

	return nil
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

func printResult(cmd usecases.Command) error {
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
	default:
		// Nothing to print
	}

	return nil
}

func printUsage() {
	fmt.Println("Usage: go run ./cmd/main.go <command> [arguments]")
	fmt.Println()
	fmt.Println("Available commands:")
	fmt.Println("  create-bank-account <name> <balance>")
	fmt.Println("  list-bank-accounts")
	fmt.Println("  create-category <type> <name>")
	fmt.Println("  list-categories")
	fmt.Println("  create-operation <type> <bankAccountID> <amount> <date YYYY-MM-DD> <categoryID> <description>")
	fmt.Println("  list-operations [--account <id>] [--category <id>] [--type income|expense] [--from YYYY-MM-DD] [--to YYYY-MM-DD]")
	fmt.Println("  calculate-cash-flow [<from YYYY-MM-DD> <to YYYY-MM-DD>]")
	fmt.Println()
}
