package main

import (
	"context"
	"fmt"
	"os"

	"github.com/digitalocean/godo"
	"golang.org/x/oauth2"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// TokenSource é necessário para a autenticação OAuth2 da DigitalOcean
type TokenSource struct {
	AccessToken string
}

func (t *TokenSource) Token() (*oauth2.Token, error) {
	return &oauth2.Token{
		AccessToken: t.AccessToken,
	}, nil
}

// ListDigitalOceanHandler realiza o inventário de Droplets na nuvem secundária
func ListDigitalOceanHandler(ctx context.Context, req *mcp.CallToolRequest, input EmptyInput) (*mcp.CallToolResult, GenericOutput, error) {
	// 1. Busca o Token da variável de ambiente do WSL
	token := os.Getenv("DO_TOKEN")
	if token == "" {
		return nil, GenericOutput{}, fmt.Errorf("erro: variável de ambiente DO_TOKEN não encontrada no WSL")
	}

	// 2. Configura o cliente autenticado
	tokenSource := &TokenSource{AccessToken: token}
	oauthClient := oauth2.NewClient(ctx, tokenSource)
	client := godo.NewClient(oauthClient)

	// 3. Busca a lista de Droplets (VMs)
	droplets, _, err := client.Droplets.List(ctx, &godo.ListOptions{})
	if err != nil {
		return nil, GenericOutput{}, fmt.Errorf("falha ao listar Droplets na DigitalOcean: %w", err)
	}

	report := "🌊 INVENTÁRIO DIGITALOCEAN (CLOUD B):\n"
	
	if len(droplets) == 0 {
		report += "Nenhum Droplet ativo localizado na conta.\n"
	} else {
		for _, d := range droplets {
			ip := "N/A"
			if len(d.Networks.V4) > 0 {
				ip = d.Networks.V4[0].IPAddress
			}
			report += fmt.Sprintf("- Name: %s | Region: %s | IP: %s | Status: %s | Image: %s\n", 
				d.Name, d.Region.Slug, ip, d.Status, d.Image.Distribution)
		}
	}

	// 4. Busca informações de conta (opcional, para dar contexto de limites)
	account, _, err := client.Account.Get(ctx)
	if err == nil {
		report += fmt.Sprintf("\n📊 Status da Conta: %s | Limite de Droplets: %d\n", account.Status, account.DropletLimit)
	}

	return nil, GenericOutput{Report: report}, nil
}
