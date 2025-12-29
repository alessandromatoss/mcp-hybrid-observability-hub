package main

import (
	"context"
	"fmt"
	"github.com/docker/docker/api/types"
	"github.com/docker/docker/client"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func ListDockerHandler(ctx context.Context, req *mcp.CallToolRequest, input EmptyInput) (*mcp.CallToolResult, GenericOutput, error) {
	// Inicializa o cliente Docker apontando para o ambiente local
	cli, err := client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
	if err != nil {
		return nil, GenericOutput{}, fmt.Errorf("erro Docker: %w", err)
	}
	defer cli.Close()

	// Na v24, o retorno é um slice []types.Container
	containers, err := cli.ContainerList(ctx, types.ContainerListOptions{})
	if err != nil {
		return nil, GenericOutput{}, fmt.Errorf("erro lista Docker: %w", err)
	}

	report := "🐳 INVENTÁRIO DE CONTAINERS (LOCAL - PREDATOR):\n"
	if len(containers) == 0 {
		report += "Nenhum container ativo localizado.\n"
	}
	
	for _, c := range containers {
		name := "unknown"
		if len(c.Names) > 0 {
			// Remove a barra "/" inicial do nome do container
			name = c.Names[0][1:] 
		}
		report += fmt.Sprintf("- Name: %s | Image: %s | Status: %s\n", name, c.Image, c.Status)
	}

	return nil, GenericOutput{Report: report}, nil
}
