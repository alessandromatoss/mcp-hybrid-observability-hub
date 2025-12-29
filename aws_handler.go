package main

import (
	"context"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// AuditS3Handler realiza a auditoria de segurança e governança nos buckets S3
func AuditS3Handler(ctx context.Context, req *mcp.CallToolRequest, input EmptyInput) (*mcp.CallToolResult, GenericOutput, error) {
	// 1. Carrega a configuração da AWS usando o perfil definido no ambiente (zabbix-prod)
	cfg, err := config.LoadDefaultConfig(ctx)
	if err != nil {
		return nil, GenericOutput{}, fmt.Errorf("falha ao carregar configuração AWS: %w", err)
	}

	// 2. Instancia o cliente S3
	s3Client := s3.NewFromConfig(cfg)

	// 3. Lista os buckets existentes
	buckets, err := s3Client.ListBuckets(ctx, &s3.ListBucketsInput{})
	if err != nil {
		return nil, GenericOutput{}, fmt.Errorf("falha ao listar buckets S3: %w", err)
	}

	report := "🛡️ RELATÓRIO DE GOVERNANÇA S3 (AWS):\n"
	
	for _, b := range buckets.Buckets {
		name := *b.Name
		report += fmt.Sprintf("\n--- Bucket: %s ---\n", name)

		// Auditoria de Public Access Block
		pab, err := s3Client.GetPublicAccessBlock(ctx, &s3.GetPublicAccessBlockInput{Bucket: &name})
		if err == nil && pab.PublicAccessBlockConfiguration != nil {
			conf := pab.PublicAccessBlockConfiguration
			if conf.BlockPublicAcls != nil && *conf.BlockPublicAcls {
				report += "✅ Acesso Público: BLOQUEADO (Conforme)\n"
			} else {
				report += "⚠️ Acesso Público: ACLs não bloqueadas totalmente\n"
			}
		} else {
			report += "⚠️ Public Access Block: Não configurado ou erro na leitura\n"
		}

		// Auditoria de Criptografia (Correção do erro 'enc not used')
		enc, err := s3Client.GetBucketEncryption(ctx, &s3.GetBucketEncryptionInput{Bucket: &name})
		if err != nil {
			report += "❌ Criptografia: NÃO HABILITADA (Risco de Compliance)\n"
		} else if enc.ServerSideEncryptionConfiguration != nil {
			report += "✅ Criptografia: ATIVA (SSE configurado)\n"
		} else {
			report += "⚠️ Criptografia: Status indeterminado\n"
		}
	}

	// Retorna o relatório formatado na struct padronizada
	return nil, GenericOutput{Report: report}, nil
}
