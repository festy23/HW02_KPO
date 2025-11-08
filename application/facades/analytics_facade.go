package facades

import (
	"context"

	"github.com/google/uuid"

	"hw02_kpo/domain/enums"
	"hw02_kpo/domain/repositories"
)

type CashFlowSummary struct {
	Income  float64
	Expense float64
}

type AnalyticsFacade struct {
	operations repositories.OperationRepository
}

func NewAnalyticsFacade(operationRepo repositories.OperationRepository) *AnalyticsFacade {
	return &AnalyticsFacade{
		operations: operationRepo,
	}
}

func (f *AnalyticsFacade) CalculateCashFlow(ctx context.Context, filter OperationFilter) (CashFlowSummary, error) {
	operations, err := f.operations.List(ctx, toOperationFilter(filter))
	if err != nil {
		return CashFlowSummary{}, err
	}

	var summary CashFlowSummary
	for _, op := range operations {
		switch op.Type {
		case enums.OperationTypeIncome:
			summary.Income += op.Amount
		case enums.OperationTypeExpense:
			summary.Expense += op.Amount
		}
	}

	return summary, nil
}

func (f *AnalyticsFacade) SpendingByCategory(ctx context.Context, filter OperationFilter) (map[uuid.UUID]float64, error) {
	operations, err := f.operations.List(ctx, toOperationFilter(filter))
	if err != nil {
		return nil, err
	}

	result := make(map[uuid.UUID]float64)
	for _, op := range operations {
		if op.Type != enums.OperationTypeExpense {
			continue
		}

		result[op.CategoryID] += op.Amount
	}

	return result, nil
}

func (f *AnalyticsFacade) MonthlyCashFlow(ctx context.Context, filter OperationFilter) (map[string]CashFlowSummary, error) {
	operations, err := f.operations.List(ctx, toOperationFilter(filter))
	if err != nil {
		return nil, err
	}

	result := make(map[string]CashFlowSummary)
	for _, op := range operations {
		month := op.Date.UTC().Format("2006-01")
		summary := result[month]
		switch op.Type {
		case enums.OperationTypeIncome:
			summary.Income += op.Amount
		case enums.OperationTypeExpense:
			summary.Expense += op.Amount
		}
		result[month] = summary
	}

	return result, nil
}
