# Go Transactions Validate

Microserviço em Go para validação de transações financeiras. Este projeto utiliza o framework [Gin](https://github.com/gin-gonic/gin) para expor uma API REST que recebe e valida payloads de transações.

## 🚀 Funcionalidades

A API valida os seguintes aspectos de uma transação:

1.  **Estrutura dos Dados**: Verifica campos obrigatórios e tipos de dados.
2.  **Validação de UUIDs**: Garante que `payerID` e `payeeID` sejam UUIDs válidos (v4).
3.  **Integridade da Transação**:
    *   `payerID` deve ser diferente de `payeeID`.
    *   O `totalValue` declarado deve bater exatamente com a soma dos itens (`quantity * unitPrice`).
4.  **Regras de Itens**:
    *   Não é permitido misturar itens do tipo `physical` e `digital` na mesma transação.
    *   Itens devem ter preço e quantidade válidos.

## 🛠️ Tecnologias Utilizadas

*   **Go** (Golang) 1.25+
*   **Gin Web Framework**: Roteamento e Middleware HTTP.
*   **Go Playground Validator**: Validação de structs e campos.
*   **Testify**: Asserções para testes unitários.
*   **Slog**: Log estruturado (JSON).

## 📦 Como Rodar

Este projeto inclui um `Makefile` para facilitar as operações comuns.

### Pré-requisitos

*   Go instalado.
*   Make (opcional, mas recomendado).

## 📝 Documentação da API

### POST `/api/validate`

Valida uma nova transação.

**Request Body (JSON):**

```json
{
  "totalValue": 150.50,
  "payerID": "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11",
  "payeeID": "d637dfc8-132d-451e-8485-610118670c53",
  "items": [
    {
      "name": "Mouse Gamer",
      "quantity": 1,
      "unitPrice": 150.50,
      "type": "physical"
    }
  ]
}
```

**Respostas:**

*   **200 OK**: Transação válida.
    ```json
    {
      "status": "approved"
    }
    ```

*   **400 Bad Request**: Exemplo de Erro de validação/campos inválidos.
    ```json
    {
    "reason": {
        "Items": "Items não pode ser vazio",
        "PayeeID": "PayeeID não é um UUID válido.",
        "PayerID": "PayerID não é um UUID válido.",
        "TotalValue": "TotalValue é obrigatório."
    },
    "status": "denied"
    }
    ```
    Ou para erros de lógica de negócio:
    ```json
    {
      "status": "denied",
      "reason": "A soma dos itens não bate com o valor total."
    }
    ```
    ```json
    {
      "status": "denied",
      "reason": "Não é permitido misturar itens físicos e digitais"
    }
    ```
    ```json
    {
      "status": "denied",
      "reason": "ID do pagador deve ser diferente do ID do recebedor"
    }
    ```

*   **422 Unprocessable Entity**: JSON malformado.
    ```json
        {
          "error": "Payload inválido",
        }
    ```

## 🧪 Testes

Os testes cobrem:
*   Sucesso na validação.
*   Falha por JSON inválido.
*   Falha por campos obrigatórios ausentes.
*   Falha por IDs iguais (Payer == Payee).
*   Falha por mistura de tipos de itens.
*   Falha por divergência no valor total.

### Comandos Disponíveis

*   **Rodar a aplicação**:
    ```bash
    make run
    # ou
    go run cmd/main.go
    ```
    O servidor iniciará em `http://localhost:8080`.

*   **Rodar Testes**:
    ```bash
    make test
    # ou
    go test ./... -v
    ```

*   **Compilar Binário**:
    ```bash
    make build
    ```
    O executável será gerado na pasta `bin/`.

*   **Limpar Build**:
    ```bash
    make clean
    ```