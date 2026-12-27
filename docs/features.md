# Funcionalidades e usos possíveis

## O que o projeto entrega

O A51 Server Linux reutiliza um Galaxy A51 4G SM-A515F como computador de baixo consumo para os serviços escolhidos pelo usuário. O sistema é Linux ARM64 nativo, sem a interface Android nem um desktop completo. O projeto fornece o painel, scripts e instruções para construir e configurar o port upstream. O telefone não é entregue com uma ROM pronta: cada usuário constrói a própria imagem com seus componentes.

## Painel de monitoramento opcional (HUD)

A instalação base do Linux funciona por console/SSH, sem desktop gráfico. O HUD é um serviço visual independente e opcional; pode ser desativado ou nem ser instalado sem interromper os serviços do servidor.

| Recurso | O que mostra ou faz |
|---|---|
| Monitor | CPU total, oito núcleos, temperatura de CPU, histórico de cinco minutos e clocks atuais/limites dos quatro núcleos LITTLE e quatro BIG em GHz; RAM usada/total/disponível e histórico, zRAM, disco disponível, tipo de conexão local, SSID ativo quando Wi-Fi, IP, tráfego em Mbps, bateria e SSH. |
| Relógio | Hora grande no fuso escolhido, data, temperatura externa e máximas/mínimas da cidade configurada; resumo CPU, RAM, disco, bateria, tipo de conexão, SSID ativo quando Wi-Fi, IP e SSH. |
| Rede | Tráfego RX/TX em tempo real e histórico, interface em uso, SSID associado quando confirmado, IP local, sinal Wi-Fi, bytes recebidos/enviados e SSH. |
| Saúde | Temperatura CPU e bateria, capacidade reportada, tensão/corrente e limite de carga da bateria, estado de carregamento/alimentação externa, uptime, RAM e zRAM disponíveis. |
| Brilho | Ajuste da iluminação e persistência da preferência. |
| Rotação | Três orientações: paisagem nos dois sentidos e retrato nativo, com controle de toque coerente; não depende de acelerômetro funcional. |
| Economia manual | Apaga o LCD, libera framebuffer/cache e mantém somente os pequenos recursos necessários para despertar o HUD. |
| Economia automática | Apaga a tela na falta de alimentação externa (teste físico: cerca de 5 s); servidor permanece funcionando. Power mostra a tela temporariamente por 30 s, e o retorno da alimentação restaura a preferência que tinha antes. |
| Reiniciar/desligar | Controles locais com confirmação que expira, sem comandos acidentais após apagar a tela. |
| Persistência | Modo escolhido, rotação e brilho; configuração opcional de cidade/fuso. |
| Recuperação | Detecta console que interfere com framebuffer e restaura a tela automaticamente. |

Os clocks são os valores informados pelo kernel (scaling_cur_freq / scaling_max_freq), atualizados com a telemetria normal a cada 5 segundos; o HUD não altera clocks nem desativa proteções. Os gráficos são um histórico curto de telemetria local, não medem conexões ou sessões de aplicativos. O indicador de conexão distingue Wi-Fi, USB, Ethernet e offline conforme a interface local com IPv4 e link válido. O SSID Wi-Fi associado é consultado diretamente pelo ioctl de leitura SIOCGIWESSID no ciclo normal de telemetria, sem scans, processos adicionais ou polling do NetworkManager. Se o driver não retornar o nome, aparece SSID: INDISPONÍVEL; ao perder conexão ou trocar de interface, o nome anterior não é mantido. O indicador não comprova acesso externo à internet. A RAM disponível é estimativa MemAvailable do Linux, não total menos RAM usada. Os números de armazenamento usam GiB/MiB, descontando a reserva do sistema.

## Infraestrutura do servidor

- SSH por USB/RNDIS e Wi-Fi, com autenticação por chave recomendada.
- Firewall IPv4 e IPv6 com backend iptables-legacy, acesso LAN/loopback e regras verificadas no dispositivo.
- Wake lock para não suspender o sistema ao desligar a tela.
- Serviço OpenRC para iniciar o painel após boot, gerenciamento de cgroups e logs limitados.
- Limite de carga de 80% opcional, conforme suporte do driver; a bateria pode permanecer em 100% sem carregar se já estava cheia.
- [Controle adaptativo opcional de CPU](cpu-profile.md), exclusivo para o A51 4G Exynos 9611 compatível, com tetos de clock dinâmicos e proteção térmica original preservada.
- Docker/Compose/crun opcionais, com limites de CPU/RAM validados e teste de rede de contêiner.
- PostgreSQL com benchmark sintético local, sem expor portas ou usar dados reais.
- Script de verificação local somente leitura, console de fallback e instruções para recuperação stock.

## Utilidades e possibilidades

| Categoria | Exemplos | Estado |
|---|---|---|
| Web e APIs | Site estático, backends REST, serviço local de aplicação | HTTP de teste em contêiner validado; cada app precisa de teste de carga |
| Banco de dados | PostgreSQL, SQLite, cache de aplicações | PostgreSQL sintético validado; não há garantia de produção |
| Automação | Tarefas agendadas, bots, integração de sistemas, scraping autorizado | Compatibilidade de cada pacote a validar |
| Monitoramento | Verificador de disponibilidade, coleta de métricas, painel de rede | HUD e telemetria local testados; stacks adicionais a validar |
| Desenvolvimento | Git privado, ambientes de laboratório, pequenos serviços de desenvolvimento | Possível, não instalado nesta versão |
| Arquivos | SFTP, compartilhamento LAN, sincronização, cópias de segurança | SSH validado; outras ferramentas requerem instalação e testes |
| Casa inteligente | MQTT, Home Assistant ou serviços de DNS local | Candidatos; dependências/kernel e isolamento devem ser avaliados |
| Jogos | Backend de jogos pequenos, rankings, saves, inventários e multiplayer leve | Candidatos; carga e latência dependem da aplicação |
| Mídia pessoal | Organizador de uma biblioteca autorizada e serviços sem transcodificação pesada | Não testado para streaming/transcodificação de grande escala |
| IA e processamento | Scripts leves, pequenos modelos compatíveis com ARM64 | Não validado para modelos grandes; sem garantia de aceleração |

Não execute todos os serviços ao mesmo tempo sem medir RAM, CPU, temperatura, I/O e rede. O hardware é limitado; transcodificação pesada, IA grande, workloads de jogos 3D e aplicações de alto tráfego não estão validados.

## O que não está incluído

O sistema não contém uma central de instalação de todos os servidores acima, serviços públicos, hospedagem garantida, aplicativo Android, ROM pronta, firmware de terceiros ou dados de usuários. O kernel antigo e o estado do dispositivo merecem atenção. Os testes foram feitos em rede local; cada pessoa decide como hospedar seus serviços. Para acesso externo, recomendamos isolamento de rede, revisão de segurança e backups independentes.

Veja [tutorial de uso](quick-start.md), [build nativo](build-native.md) e [métricas reais](server-readiness.md).

### Leitura da bateria
O HUD exibe o SOC informado pelo driver, não recalcula a porcentagem pela tensão. A aba Saúde também exibe tensão e corrente e marca tensão baixa (<3,65 V) durante descarga. É um aviso auxiliar, não uma calibração nem desligamento automático. O driver SM5713 calcula o contador de carga a partir do próprio SOC; não é uma verificação independente.

## Clocks no HUD

Prévia com dados ilustrativos (sem IP, cidade ou configuração privada do aparelho).

![Monitor com clocks LITTLE e BIG em paisagem](screenshots/monitor-clocks-landscape.png)

![Monitor com clocks em orientação retrato](screenshots/monitor-clocks-portrait.png)
