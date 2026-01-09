package services_test

import (
	"testing"

	"github.com/barretot/go-transactions-validate/internal/dto"
	"github.com/barretot/go-transactions-validate/internal/services"
	"github.com/stretchr/testify/assert"
)

func TestValidateTransactions_Success(t *testing.T) {
	payload := dto.TransactionsDto{
		TotalValue: 100.0,
		PayerID:    "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11",
		PayeeID:    "d637dfc8-132d-451e-8485-610118670c53",
		Items: []dto.TransactionsItems{
			{Name: "Item 1", Quantity: 1, UnityPrice: 100.0, Type: "physical"},
		},
	}

	err := services.ValidateTransactions(payload)
	assert.NoError(t, err)
}

func TestValidateTransactions_SamePayerAndPayee(t *testing.T) {
	id := "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11"
	payload := dto.TransactionsDto{
		TotalValue: 100.0,
		PayerID:    id,
		PayeeID:    id,
		Items: []dto.TransactionsItems{
			{Name: "Item 1", Quantity: 1, UnityPrice: 100.0, Type: "physical"},
		},
	}

	err := services.ValidateTransactions(payload)
	assert.Error(t, err)
	assert.Equal(t, "ID do pagador deve ser diferente do ID do recebedor", err.Error())
}

func TestValidateTransactions_MixedItemTypes(t *testing.T) {
	payload := dto.TransactionsDto{
		TotalValue: 200.0,
		PayerID:    "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11",
		PayeeID:    "d637dfc8-132d-451e-8485-610118670c53",
		Items: []dto.TransactionsItems{
			{Name: "Item 1", Quantity: 1, UnityPrice: 100.0, Type: "physical"},
			{Name: "Item 2", Quantity: 1, UnityPrice: 100.0, Type: "digital"},
		},
	}

	err := services.ValidateTransactions(payload)
	assert.Error(t, err)
	assert.Equal(t, "Não é permitido misturar itens físicos e digitais", err.Error())
}

func TestValidateTransactions_TotalMismatch(t *testing.T) {
	payload := dto.TransactionsDto{
		TotalValue: 500.0,
		PayerID:    "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11",
		PayeeID:    "d637dfc8-132d-451e-8485-610118670c53",
		Items: []dto.TransactionsItems{
			{Name: "Item 1", Quantity: 1, UnityPrice: 100.0, Type: "physical"},
		},
	}

	err := services.ValidateTransactions(payload)
	assert.Error(t, err)
	assert.Equal(t, "A soma dos itens não bate com o valor total.", err.Error())
}
