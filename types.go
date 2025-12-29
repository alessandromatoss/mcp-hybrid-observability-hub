package main

// Entrada padrão para ferramentas que não precisam de argumentos
type EmptyInput struct{}

// Saída padrão para facilitar a leitura da Kiro
type GenericOutput struct {
	Report string `json:"report" jsonschema:"O relatório detalhado da operação"`
}
