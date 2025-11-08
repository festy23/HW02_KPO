package importers

import (
	"fmt"

	"gopkg.in/yaml.v3"

	"hw02_kpo/application/facades"
	appimporters "hw02_kpo/application/importers"
)

func NewYAMLImporter(
	bank *facades.BankAccountFacade,
	category *facades.CategoryFacade,
	operation *facades.OperationFacade,
) appimporters.Importer {
	return appimporters.NewBaseImporter(
		newBankAccountWriter(bank),
		newCategoryWriter(category),
		newOperationWriter(operation),
		func(data []byte) (appimporters.Dataset, error) {
			var dataset appimporters.Dataset
			if err := yaml.Unmarshal(data, &dataset); err != nil {
				return appimporters.Dataset{}, fmt.Errorf("yaml: %w", err)
			}
			return dataset, nil
		},
	)
}
