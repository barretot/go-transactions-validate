package utils

import "github.com/go-playground/validator/v10"

func GetErrorMessage(fieldErr validator.FieldError) string {
	field := fieldErr.Field()

	switch fieldErr.Tag() {
	case "required":
		return field + " é obrigatório."
	case "numeric":
		return field + " deve ser numérico."
	case "min":
		return field + " não pode ser vazio"
	case "uuid":
		return field + " não é um UUID válido."
	case "oneof":
		return field + " itens permitidos: 'digital' ou 'physical'."
	default:
		return field + " invalido."

	}
}
