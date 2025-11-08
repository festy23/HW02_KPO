package entities

type Visitor interface {
	VisitBankAccount(*BankAccount)
	VisitCategory(*Category)
	VisitOperation(*Operation)
}
