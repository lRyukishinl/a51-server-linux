# Changelog

## v0.2.1-alpha - 2026-12-27

- HUD identifica Wi-Fi, USB, Ethernet ou desconectado, em ambas as paisagens e retrato. Monitora o SSID Wi-Fi associado nos modos Monitor, Rede e Relógio; não confunde nome do perfil de conexão com nome de rede.
- Consulta local somente leitura no driver Wi-Fi (SIOCGIWESSID), no ciclo normal de telemetria, sem scans, nmcli ou processos adicionais. Nome ausente é apresentado como indisponível, e tráfego anterior não é transferido para outra interface.
- 26 testes Go aprovados no Galaxy A51, incluindo coleta real do SSID ativo (sem registrar o nome), estados desconectados, validação de texto e renderização em paisagem/retrato. Verificação do framebuffer real e preferências preservadas.
- Renderizações ilustrativas atualizadas sem dados de rede privados; sem alterações no controle de clock, energia, serviços de rede ou containers.

## v0.2.0-alpha — 2026-12-27

- HUD de monitoramento: clocks atuais e limites LITTLE/BIG em GHz, em paisagem e retrato, sem consultas adicionais; 22 testes Go aprovados no aparelho.
- Controle adaptativo opcional de CPU com política térmica v3 testada em um A51, código-fonte, serviço OpenRC, validação somente leitura e trava de instância; preserva proteções térmicas do kernel. Guardas públicas adicionais validadas por testes simulados; não é overclock.

- Otimização de renderização: dois buffers lógicos reutilizáveis, cache limitado de texto rasterizado e escrita por linhas contíguas no framebuffer. Cache e buffers são liberados no modo econômico. 20 testes Go executados no A51.
- Benchmark isolado de renderização de monitor (12 quadros no aparelho, sem transferência ao LCD): aproximadamente 225 ms e 2,63 MB alocados por quadro na versão anterior; 14,6 ms e 0,46 MB após a otimização. Tempos dependem de temperatura, frequência e carga. O teste não representa toda a CPU do servidor.

- Três orientações com HUD retrato nativo, quatro telas adaptadas, mapeamento de toque e renderização parcial.
- Tensão e corrente da bateria, com aviso auxiliar em descarga abaixo de 3,65 V independentemente do percentual do driver. Sem alterar a calibração.
- 18 testes Go executados no A51, incluindo mapeamento de toque em retrato, regiões alteradas e alerta de tensão. Renderização real de 1080 × 2400 confirmada.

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
