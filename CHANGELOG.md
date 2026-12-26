# Changelog

## v0.1.0-alpha — 2026-12-26

Primeira versão experimental, somente código-fonte e documentação. Validada em um Galaxy A51 4G SM-A515F.

- Linux nativo ARM64 (postmarketOS/Nura, Alpine e OpenRC); documentação de build, recuperação e fontes upstream.
- HUD de quatro modos com gráficos CPU/RAM, tráfego, relógio/clima, energia e saúde.
- Brilho, giro, confirmação de reinício/desligamento, preferências, economia manual e economia automática com recuperação da energia.
- Atualização de regiões alteradas, cache dos dígitos do relógio, proteção contra sobrescrita do framebuffer pelo console e liberação de recursos ao apagar a tela.
- Configuração LAN de firewall e SSH, wake lock, limite de carga opcional, Docker/Compose com cgroups compatíveis e teste PostgreSQL isolado.
- 14 testes Go passaram no A51, além da verificação física do HUD, boot, alimentação e métricas de laboratório.
- Código original MIT; avisos de terceiros e licenças upstream dos patch helpers.

**Limitações:** kernel downstream antigo, testes experimentais realizados em LAN, um único aparelho validado, não há ROM/firmware distribuído nem certificação para produção.
