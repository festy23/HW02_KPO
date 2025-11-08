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
	infraexporters "hw02_kpo/infrastructure/exporters"
	infraimporters "hw02_kpo/infrastructure/importers"
	sqliterepos "hw02_kpo/infrastructure/repositories/sqlite"
	sqlitestorage "hw02_kpo/infrastructure/storage/sqlite"
)

type Container struct {
	db                   *sql.DB
	cleanup              func()
	bankFacade           *facades.BankAccountFacade
	categoryFacade       *facades.CategoryFacade
	operationFacade      *facades.OperationFacade
	analyticsFacade      *facades.AnalyticsFacade
	reconciliationFacade *facades.ReconciliationFacade
	dataIOFacade         *facades.DataIOFacade
}

func New(ctx context.Context) (*Container, error) {
	db, cleanup, err := setupDatabase(ctx)
	if err != nil {
		return nil, err
	}

	bankRepository := sqliterepos.NewBankAccountRepository(db)
	categoryRepository := sqliterepos.NewCategoryRepository(db)
	operationRepository := sqliterepos.NewOperationRepository(db)

	bankFacade := facades.NewBankAccountFacade(bankRepository)
	categoryFacade := facades.NewCategoryFacade(categoryRepository)
	operationFacade := facades.NewOperationFacade(operationRepository)
	analyticsFacade := facades.NewAnalyticsFacade(operationRepository)
	reconciliationFacade := facades.NewReconciliationFacade(bankRepository, operationRepository)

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

	dataIOFacade := facades.NewDataIOFacade(importerResolver, exporterResolver)

	return &Container{
		db:                   db,
		cleanup:              cleanup,
		bankFacade:           bankFacade,
		categoryFacade:       categoryFacade,
		operationFacade:      operationFacade,
		analyticsFacade:      analyticsFacade,
		reconciliationFacade: reconciliationFacade,
		dataIOFacade:         dataIOFacade,
	}, nil
}

func (c *Container) Close() error {
	if c.cleanup != nil {
		c.cleanup()
	}
	return nil
}

func (c *Container) BankAccounts() *facades.BankAccountFacade {
	return c.bankFacade
}

func (c *Container) Categories() *facades.CategoryFacade {
	return c.categoryFacade
}

func (c *Container) Operations() *facades.OperationFacade {
	return c.operationFacade
}

func (c *Container) Analytics() *facades.AnalyticsFacade {
	return c.analyticsFacade
}

func (c *Container) Reconciliation() *facades.ReconciliationFacade {
	return c.reconciliationFacade
}

func (c *Container) DataIO() *facades.DataIOFacade {
	return c.dataIOFacade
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
