package importers

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	"hw02_kpo/application/facades"
	appimporters "hw02_kpo/application/importers"
)

func NewCSVImporter(
	bank *facades.BankAccountFacade,
	category *facades.CategoryFacade,
	operation *facades.OperationFacade,
) appimporters.Importer {
	return appimporters.NewBaseImporter(
		newBankAccountWriter(bank),
		newCategoryWriter(category),
		newOperationWriter(operation),
		parseCSV,
	)
}

func parseCSV(data []byte) (appimporters.Dataset, error) {
	reader := csv.NewReader(bytes.NewReader(data))
	reader.FieldsPerRecord = -1

	var dataset appimporters.Dataset
	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return appimporters.Dataset{}, err
		}
		if len(record) == 0 {
			continue
		}

		kind := strings.TrimSpace(strings.ToLower(record[0]))
		if kind == "" || kind == "type" {
			continue
		}

		switch kind {
		case "bank_account":
			if len(record) < 4 {
				return appimporters.Dataset{}, fmt.Errorf("invalid bank_account record: %v", record)
			}
			balance, err := strconv.ParseFloat(record[3], 64)
			if err != nil {
				return appimporters.Dataset{}, fmt.Errorf("invalid bank_account balance %q: %w", record[3], err)
			}
			dataset.BankAccounts = append(dataset.BankAccounts, appimporters.BankAccountRecord{
				ID:      strings.TrimSpace(record[1]),
				Name:    strings.TrimSpace(record[2]),
				Balance: balance,
			})
		case "category":
			if len(record) < 4 {
				return appimporters.Dataset{}, fmt.Errorf("invalid category record: %v", record)
			}
			dataset.Categories = append(dataset.Categories, appimporters.CategoryRecord{
				ID:   strings.TrimSpace(record[1]),
				Type: strings.TrimSpace(record[2]),
				Name: strings.TrimSpace(record[3]),
			})
		case "operation":
			if len(record) < 8 {
				return appimporters.Dataset{}, fmt.Errorf("invalid operation record: %v", record)
			}
			amount, err := strconv.ParseFloat(record[4], 64)
			if err != nil {
				return appimporters.Dataset{}, fmt.Errorf("invalid operation amount %q: %w", record[4], err)
			}
			date := strings.TrimSpace(record[5])
			if _, err := time.Parse(time.RFC3339, date); err != nil {
				return appimporters.Dataset{}, fmt.Errorf("invalid operation date %q: %w", record[5], err)
			}
			description := ""
			if len(record) > 6 {
				description = strings.TrimSpace(record[6])
			}
			categoryID := ""
			if len(record) > 7 {
				categoryID = strings.TrimSpace(record[7])
			}
			dataset.Operations = append(dataset.Operations, appimporters.OperationRecord{
				ID:            strings.TrimSpace(record[1]),
				Type:          strings.TrimSpace(record[2]),
				BankAccountID: strings.TrimSpace(record[3]),
				Amount:        amount,
				Date:          date,
				Description:   description,
				CategoryID:    categoryID,
			})
		default:
			return appimporters.Dataset{}, fmt.Errorf("unknown record type %q", kind)
		}
	}

	return dataset, nil
}
