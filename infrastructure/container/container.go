package container

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	appexporters "hw02_kpo/application/exporters"
	"hw02_kpo/application/facades"
	appimporters "hw02_kpo/application/importers"
	"hw02_kpo/application/usecases"
	"hw02_kpo/domain/factories"
	"hw02_kpo/infrastructure/commands"
	console "hw02_kpo/infrastructure/console"
	infraexporters "hw02_kpo/infrastructure/exporters"
	infraimporters "hw02_kpo/infrastructure/importers"
	sqliterepos "hw02_kpo/infrastructure/repositories/sqlite"
	sqlitestorage "hw02_kpo/infrastructure/storage/sqlite"
)

type Container struct {
	db       *sql.DB
	cleanup  func()
	registry *commands.Registry
	app      *console.App
}

func New(ctx context.Context) (*Container, error) {
	db, cleanup, err := setupDatabase(ctx)
	if err != nil {
		return nil, err
	}

	bankRepository := sqliterepos.NewBankAccountRepository(db)
	categoryRepository := sqliterepos.NewCategoryRepository(db)
	operationRepository := sqliterepos.NewOperationRepository(db)

	bankFacade := facades.NewBankAccountFacade(bankRepository, factories.BankAccountFactory{})
	categoryFacade := facades.NewCategoryFacade(categoryRepository, factories.CategoryFactory{})
	operationFacade := facades.NewOperationFacade(operationRepository, factories.OperationFactory{})
	analyticsFacade := facades.NewAnalyticsFacade(operationRepository)
	reconciliationFacade := facades.NewReconciliationFacade(bankRepository, operationRepository)

	registry := commands.NewRegistry(usecases.StdoutMetricsRecorder{})
	registerUseCases(registry, bankFacade, categoryFacade, operationFacade, analyticsFacade, reconciliationFacade)

	app := console.NewApp(registry)

	return &Container{
		db:       db,
		cleanup:  cleanup,
		registry: registry,
		app:      app,
	}, nil
}

func (c *Container) App() *console.App {
	return c.app
}

func (c *Container) Close() error {
	if c.cleanup != nil {
		c.cleanup()
	}
	return nil
}

func setupDatabase(ctx context.Context) (*sql.DB, func(), error) {
	root := "data"
	if err := os.MkdirAll(root, 0o755); err != nil {
		return nil, nil, fmt.Errorf("create data dir: %w", err)
	}

	dbPath := filepath.Join(root, "hw02.db")

	db, err := sqlitestorage.Open(dbPath)
	if err != nil {
		return nil, nil, fmt.Errorf("open database: %w", err)
	}

	cleanup := func() {
		_ = db.Close()
	}

	if err := sqlitestorage.ApplyMigrations(ctx, db, "migrations"); err != nil {
		cleanup()
		return nil, nil, fmt.Errorf("apply migrations: %w", err)
	}

	return db, cleanup, nil
}

func registerUseCases(
	registry *commands.Registry,
	bankFacade *facades.BankAccountFacade,
	categoryFacade *facades.CategoryFacade,
	operationFacade *facades.OperationFacade,
	analyticsFacade *facades.AnalyticsFacade,
	reconciliationFacade *facades.ReconciliationFacade,
) {
	importerResolver := func(format string) (appimporters.Importer, error) {
		switch strings.ToLower(format) {
		case "json":
			return infraimporters.NewJSONImporter(bankFacade, categoryFacade, operationFacade), nil
		case "csv":
			return infraimporters.NewCSVImporter(bankFacade, categoryFacade, operationFacade), nil
		case "yaml", "yml":
			return infraimporters.NewYAMLImporter(bankFacade, categoryFacade, operationFacade), nil
		case "":
			return nil, fmt.Errorf("import format is required")
		default:
			return nil, fmt.Errorf("unknown import format %q", format)
		}
	}

	exporterResolver := func(format string) (appexporters.Exporter, error) {
		switch strings.ToLower(format) {
		case "json":
			return infraexporters.NewJSONExporter(bankFacade, categoryFacade, operationFacade), nil
		case "csv":
			return infraexporters.NewCSVExporter(bankFacade, categoryFacade, operationFacade), nil
		case "yaml", "yml":
			return infraexporters.NewYAMLExporter(bankFacade, categoryFacade, operationFacade), nil
		case "":
			return nil, fmt.Errorf("export format is required")
		default:
			return nil, fmt.Errorf("unknown export format %q", format)
		}
	}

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
	registry.MustRegister("spending-by-category", func() usecases.Command {
		return &usecases.SpendingByCategoryCommand{
			Analytics:  analyticsFacade,
			Categories: categoryFacade,
		}
	})
	registry.MustRegister("monthly-cash-flow", func() usecases.Command {
		return &usecases.MonthlyCashFlowCommand{Facade: analyticsFacade}
	})
	registry.MustRegister("import-data", func() usecases.Command {
		return &usecases.ImportDataCommand{
			Facade: facades.NewDataIOFacade(importerResolver, exporterResolver),
		}
	})
	registry.MustRegister("export-data", func() usecases.Command {
		return &usecases.ExportDataCommand{
			Facade: facades.NewDataIOFacade(importerResolver, exporterResolver),
		}
	})
	registry.MustRegister("reconcile-bank-account", func() usecases.Command {
		return &usecases.ReconcileBankAccountBalanceCommand{Facade: reconciliationFacade}
	})
}
