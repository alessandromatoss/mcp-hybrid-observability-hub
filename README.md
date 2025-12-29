# 🌐 Hybrid Observability Hub (MCP Server)

**Especialista:** Alessandro Matos  
**Foco:** Gestão de Dados, Observabilidade de Negócio e AIOps

## 📝 Descrição
Este projeto é um servidor **MCP (Model Context Protocol)** desenvolvido em **Go**. Ele atua como um hub central de governança, permitindo que agentes de IA (como o Gemini/Kiro) auditem e gerenciem infraestruturas híbridas e multicloud complexas através de uma interface unificada.

## 🏗️ Arquitetura do Ecossistema
O hub integra quatro pilares críticos de infraestrutura:
- **AWS Cloud:** Auditoria de segurança em buckets S3 e compliance de criptografia (AES256/KMS).
- **DigitalOcean:** Gestão de custos (FinOps) e inventário de Droplets para agilidade cloud.
- **Docker (Local):** Monitoramento de stacks de observabilidade (OpenTelemetry, VictoriaMetrics, Loki, Grafana).
- **Vagrant/VirtualBox:** Orquestração de laboratórios de virtualização para simulação de ambientes on-premises.

## 🚀 Visão de AIOps
Diferente de scripts tradicionais, este Hub foi desenhado para alimentar modelos de linguagem com contexto real de infraestrutura, permitindo:
1. **Análise de Causa Raiz (RCA)** assistida por IA.
2. **Auditorias Automáticas** de conformidade e custos.
3. **Redução de MTTR** através de comandos de voz/texto para remediação.

## 🛠️ Tecnologias Utilizadas
- **Linguagem:** Go (Golang) v1.24+
- **Protocolo:** MCP (Model Context Protocol)
- **SDKs:** AWS SDK v2, DigitalOcean Godo, Docker Moby SDK
- **Ambiente:** WSL2 (Ubuntu) integrado ao Windows Host
