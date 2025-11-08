package importers

import (
	"encoding/json"

	"hw02_kpo/application/facades"
	appimporters "hw02_kpo/application/importers"
)

func NewJSONImporter(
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
			if err := json.Unmarshal(data, &dataset); err != nil {
				return appimporters.Dataset{}, err
			}
			return dataset, nil
		},
	)
}
