package exporters

import (
	"encoding/json"
	"fmt"
	"os"

	appexporters "hw02_kpo/application/exporters"
	"hw02_kpo/application/facades"
	appimporters "hw02_kpo/application/importers"
)

func NewJSONExporter(
	bank *facades.BankAccountFacade,
	category *facades.CategoryFacade,
	operation *facades.OperationFacade,
) appexporters.Exporter {
	writer := func(path string, data appimporters.Dataset) error {
		bytes, err := json.MarshalIndent(data, "", "  ")
		if err != nil {
			return fmt.Errorf("marshal: %w", err)
		}
		if err := os.WriteFile(path, bytes, 0o644); err != nil {
			return fmt.Errorf("write file: %w", err)
		}
		return nil
	}

	return appexporters.NewBaseExporter(bank, category, operation, writer)
}
