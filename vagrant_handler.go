package main

import (
	"context"
	"fmt"
	"os/exec"
	"strings"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// ListVagrantHandler audita as VMs gerenciadas pelo Vagrant
func ListVagrantHandler(ctx context.Context, req *mcp.CallToolRequest, input EmptyInput) (*mcp.CallToolResult, GenericOutput, error) {
	// Executa o comando vagrant global-status para ver todas as VMs no host
	// Usamos .exe se estivermos no WSL acessando o Vagrant do Windows
	cmd := exec.CommandContext(ctx, "vagrant.exe", "global-status")
	out, err := cmd.CombinedOutput()
	if err != nil {
		return nil, GenericOutput{}, fmt.Errorf("erro ao acessar Vagrant: %w", err)
	}

	report := "🏗️ INVENTÁRIO DE VIRTUALIZAÇÃO (VAGRANT/VIRTUALBOX):\n"
	report += string(out)

	// Análise simplificada de status
	if strings.Contains(string(out), "running") {
		report += "\n✅ Status: Existem VMs ativas provendo serviços.\n"
	} else {
		report += "\n⚠️ Status: Todas as VMs de laboratório estão desligadas.\n"
	}

	return nil, GenericOutput{Report: report}, nil
}
