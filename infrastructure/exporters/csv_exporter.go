package exporters

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"os"
	"strconv"
	"time"

	appexporters "hw02_kpo/application/exporters"
	"hw02_kpo/application/facades"
	appimporters "hw02_kpo/application/importers"
)

func NewCSVExporter(
	bank *facades.BankAccountFacade,
	category *facades.CategoryFacade,
	operation *facades.OperationFacade,
) appexporters.Exporter {
	writer := func(path string, data appimporters.Dataset) error {
		var buf bytes.Buffer
		w := csv.NewWriter(&buf)

		_ = w.Write([]string{"type", "id", "name", "balance"})
		for _, acc := range data.BankAccounts {
			_ = w.Write([]string{
				"bank_account",
				acc.ID,
				acc.Name,
				strconv.FormatFloat(acc.Balance, 'f', -1, 64),
			})
		}

		_ = w.Write(nil)
		_ = w.Write([]string{"type", "id", "operation_type", "name"})
		for _, cat := range data.Categories {
			_ = w.Write([]string{
				"category",
				cat.ID,
				cat.Type,
				cat.Name,
			})
		}

		_ = w.Write(nil)
		_ = w.Write([]string{"type", "id", "operation_type", "bank_account_id", "amount", "date", "description", "category_id"})
		for _, op := range data.Operations {
			date := op.Date
			if date == "" {
				date = time.Now().UTC().Format(time.RFC3339)
			}
			_ = w.Write([]string{
				"operation",
				op.ID,
				op.Type,
				op.BankAccountID,
				strconv.FormatFloat(op.Amount, 'f', -1, 64),
				date,
				op.Description,
				op.CategoryID,
			})
		}

		w.Flush()
		if err := w.Error(); err != nil {
			return err
		}

		if err := os.WriteFile(path, buf.Bytes(), 0o644); err != nil {
			return fmt.Errorf("write file: %w", err)
		}
		return nil
	}

	return appexporters.NewBaseExporter(bank, category, operation, writer)
}
