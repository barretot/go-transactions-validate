package dto

type TransactionsItems struct {
	Name       string  `json:"name" binding:"required,min=3,max=50"`
	Quantity   int64   `json:"quantity" binding:"required"`
	UnityPrice float64 `json:"unitPrice" binding:"required"`
	Type       string  `json:"type" binding:"required,oneof=digital physical"`
}

type TransactionsDto struct {
	TotalValue float64             `json:"totalValue" binding:"required"`
	PayerID    string              `json:"payerID" binding:"required,uuid"`
	PayeeID    string              `json:"payeeID" binding:"required,uuid"`
	Items      []TransactionsItems `json:"items" binding:"required,min=1,dive"`
}
