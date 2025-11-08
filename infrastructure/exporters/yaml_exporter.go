package exporters

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"

	appexporters "hw02_kpo/application/exporters"
	"hw02_kpo/application/facades"
	appimporters "hw02_kpo/application/importers"
)

func NewYAMLExporter(
	bank *facades.BankAccountFacade,
	category *facades.CategoryFacade,
	operation *facades.OperationFacade,
) appexporters.Exporter {
	writer := func(path string, data appimporters.Dataset) error {
		bytes, err := yaml.Marshal(data)
		if err != nil {
			return fmt.Errorf("yaml marshal: %w", err)
		}
		if err := os.WriteFile(path, bytes, 0o644); err != nil {
			return fmt.Errorf("write file: %w", err)
		}
		return nil
	}

	return NewBaseExporter(bank, category, operation, writer)
}
