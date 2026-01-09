package services

import (
	"github.com/barretot/go-transactions-validate/internal/dto"
)

type ValidationError struct {
	Status string
	Reason string
}

func (e *ValidationError) Error() string {
	return e.Reason
}

func ValidateTransactions(t dto.TransactionsDto) error {
	hasPhysical := false
	hasDigital := false

	for _, item := range t.Items {
		switch item.Type {
		case "physical":
			hasPhysical = true
		case "digital":
			hasDigital = true
		}

		if hasPhysical && hasDigital {
			return &ValidationError{
				Status: "denied",
				Reason: "Não é permitido misturar itens físicos e digitais",
			}
		}
	}

	if t.PayerID == t.PayeeID {
		return &ValidationError{
			Status: "denied",
			Reason: "ID do pagador deve ser diferente do ID do recebedor",
		}
	}

	var totalCalculated float64

	for _, item := range t.Items {
		totalCalculated += float64(item.Quantity) * item.UnityPrice
	}

	if totalCalculated != t.TotalValue {
		return &ValidationError{
			Status: "denied",
			Reason: "A soma dos itens não bate com o valor total.",
		}
	}

	return nil
}
