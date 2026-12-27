<div align="center">

**Gerenciador Windows:** [A51 Server Manager](https://github.com/lRyukishinl/a51-server-manager) — administração via SSH/SFTP, assistente de conexão, telemetria e acesso por VPN privada.

# A51 Server Linux

**Dê uma segunda vida ao seu Samsung Galaxy A51 como servidor Linux ARM64.**

[English version](README.en.md) · [Tutorial de instalação e uso](docs/quick-start.md) · [Build nativo](docs/build-native.md) · [Métricas e testes](docs/server-readiness.md)

**v0.2.1-alpha** · SM-A515F · Linux nativo · Alpine/Nura · OpenRC · MIT (código original)

![Foto real do A51 Server Linux em funcionamento ao lado do PC](docs/photos/monitor-real.jpg)

</div>

## O projeto

**Sistema headless por padrão:** não existe ambiente gráfico tradicional (desktop, X11, Wayland ou interface Android). O acesso e a administração são por console/SSH. A única interface visual fornecida pelo projeto é o **HUD de monitoramento opcional**, desenhado diretamente no framebuffer. O Linux e os serviços funcionam normalmente sem instalar ou iniciar o HUD.

O A51 Server Linux é um projeto experimental para transformar um telefone desativado em uma máquina dedicada à hospedagem de serviços, automação e desenvolvimento conforme a necessidade de cada usuário. Ele utiliza o port downstream do postmarketOS/Nura (Alpine Linux) para o Galaxy A51 4G, com um painel de monitoramento nativo em Go, sem Android em execução, desktop completo, X11 ou Wayland.

> **Atenção:** versão alfa, validada em um **Galaxy A51 4G SM-A515F**, Exynos 9611, 4 GB de RAM e 128 GB. Não se aplica ao A51 5G ou a outros aparelhos. O kernel downstream 4.14.113 está fora do suporte upstream. As métricas foram obtidas em rede local; a escolha da forma de hospedagem e dos serviços é do usuário. Para ambientes externos, recomendamos avaliar a segurança do kernel, isolamento de rede e backups.

## Protótipo físico em funcionamento

As fotos abaixo são do aparelho real, registradas pelo mantenedor em 26/12/2026, sem alteração visual. No monitor e no relógio, é possível ver o sistema trabalhando com cerca de 0,5% de CPU e 387–392 MiB de RAM usada nas respectivas capturas instantâneas.

![Foto real do relógio em tela cheia](docs/photos/clock-real.jpg)

As renderizações dos quatro modos mais abaixo usam dados de exemplo, para facilitar a visualização de todos os recursos.

## Funcionalidades

- **Linux nativo:** inicialização direta no Linux ARM64, sem Android em segundo plano.
- **Servidor local:** SSH via USB e Wi-Fi, firewall IPv4/IPv6 e serviço de permanência ativa; Docker, Compose e PostgreSQL opcionais.
- **HUD leve e opcional:** interface em paisagem ou retrato renderizada diretamente no framebuffer, quatro painéis, gráficos de CPU/RAM e RX/TX.
- **Monitoramento:** RAM disponível, disco, tipo de conexão local (Wi-Fi/USB/Ethernet), SSID ativo da rede Wi-Fi quando confirmado, IP, tráfego, uptime, temperatura da CPU e da bateria, carga, SSH e zRAM.
- **Relógio de mesa:** hora, data, previsão da cidade configurável e resumo do sistema; sem GPS.
- **Controle local:** brilho, três orientações (paisagem nos dois sentidos e retrato), quatro painéis, reiniciar/desligar com confirmação, preferências persistentes.
- **Economia inteligente:** apaga a tela ao perder alimentação externa, sem suspender o servidor; permite consulta temporária por 30 segundos na bateria. Quando a energia retorna, restaura a preferência anterior.
- **Carga protegida:** tensão e corrente, aviso independente de tensão baixa em descarga; limite opcional de 80% quando o driver do aparelho suporta; o HUD distingue alimentação externa de carregamento da bateria.
- **Otimizações:** renderização incremental, cache do relógio, recuperação do framebuffer após o console iniciar, liberação de memória no modo econômico.
- **Perfil adaptativo opcional de CPU:** ajusta os tetos de frequência dos grupos LITTLE/BIG sob demanda e conserva a proteção térmica original; [compatibilidade, instalação e medições](docs/cpu-profile.md).

## Quatro painéis

Renderizações do código com **dados ilustrativos**, não informações privadas de um servidor.

| Monitor e gráficos | Relógio e clima |
|---|---|
| ![Monitor](docs/screenshots/monitor.png) | ![Relógio](docs/screenshots/clock.png) |
| **Rede:** tráfego, sinal e total por interface | **Saúde:** temperaturas, carga e recursos |
| ![Rede](docs/screenshots/network.png) | ![Saúde](docs/screenshots/health.png) |

**Modo retrato (dados ilustrativos):**

![Quatro painéis em retrato](docs/screenshots/portrait.png)

## Métricas reais

Resultados medidos no SM-A515F durante os testes de laboratório em 26/12/2026. Valores variam com serviços, temperatura, rede e atividade da tela.

| Recurso / teste | Resultado observado |
|---|---:|
| RAM física / RAM utilizável | 4 GB / 3,49 GiB |
| RAM usada após inicialização sem carga | 382 MiB |
| RAM disponível após inicialização | 2,89 GiB |
| Espaço disponível da partição raiz | 101,8 GiB |
| Inicialização até SSH por Wi-Fi | 44 s |
| HUD ligado, brilho máximo (amostra) | 17,5 MiB RSS / 0,34% CPU do HUD |
| CPU total do sistema com HUD ligado (amostra) | 0,56% |
| HUD em economia (amostra) | 6,3 MiB RSS / 0,02% CPU do HUD |
| CPU total em economia (amostra) | 0,28% |
| Relógio otimizado (66 segundos) | 0,49% CPU total |
| Wi-Fi 5 GHz em LAN (SSH, sem compressão) | 202 Mbps A51 → PC; 45,6 Mbps PC → A51 |
| PostgreSQL 16.16, 100 mil registros sintéticos | 65.642 transações SELECT-only em 15 s; zero falhas |
| PostgreSQL, média / latência / RAM final | 4.388,65 TPS / 1,823 ms / 48,06 MiB |
| Economia após perda de energia | tela apagou em aproximadamente 5 s (teste físico) |
| Consulta temporária pela bateria | 30 s pelo botão Power (teste físico) |
| Testes do HUD | 26 testes Go aprovados no aparelho |

As métricas de consumo foram medidas durante versões progressivamente otimizadas do HUD; não são uma garantia de consumo máximo. O pgbench foi executado em um contêiner **isolado e descartável**, não é um teste de aplicação real nem de quantidade simultânea de usuários. O Docker estava parado ao medir o sistema ocioso. Veja [metodologia, resultados e limitações](docs/server-readiness.md) e [testes do HUD](docs/panel-design.md).

## O que você pode fazer com o servidor

| Categoria | Exemplos |
|---|---|
| Sites e APIs | Hospedar aplicações leves, APIs REST, painéis e backends |
| Bancos de dados | PostgreSQL ou SQLite, armazenamento de dados de aplicações |
| Jogos indie | Contas, rankings, saves, inventários e pequenos serviços multiplayer |
| Automação | Bots, tarefas agendadas, monitoramento de sistemas e integrações |
| Arquivos | SFTP, sincronização, backups e repositórios privados |
| Casa inteligente | MQTT, automação residencial ou DNS local, após testes de compatibilidade |

SSH, HTTP de laboratório e PostgreSQL sintético foram validados. Os demais são possibilidades que exigem instalação e testes, não serviços já incluídos. Transcodificação pesada, grandes modelos de IA e jogos 3D exigentes não foram testados.

**Confira todas as funcionalidades, controles e utilidades:** [Guia de funcionalidades](docs/features.md).

## Comece aqui

1. **Leia primeiro:** [compatibilidade, riscos e recuperação stock](docs/build-native.md). Desbloquear o bootloader apaga dados e pode afetar Knox permanentemente.
2. **Instale o Linux nativo:** o [guia de build](docs/build-native.md) documenta os commits, ferramentas e correções testados.
3. **Configure o acesso:** [tutorial de uso](docs/quick-start.md) para USB, SSH, Wi-Fi, painel, clima, energia, verificações e desligamento.
4. **Prepare o servidor:** [firewall, cgroups e Docker](docs/server-readiness.md), além de um teste sintético do PostgreSQL.
5. **Ao implantar seus serviços:** mantenha backups, teste a recuperação e avalie o isolamento da rede. Para acesso externo, considere firewall, autenticação e um túnel seguro.

### Compilar e instalar apenas o HUD (Linux já instalado)

No repositório, em Linux ARM64 ou ambiente de compilação cruzada com Go 1.27.5 (versão testada):

```sh
cd panel/native
go mod download
go vet .
CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -ldflags="-s -w" -o a51-panel .
```

Copie o binário e `a51-panel.init` ao A51 por SSH. No dispositivo:

```sh
sudo install -Dm755 a51-panel /usr/local/bin/a51-panel
sudo install -Dm755 a51-panel.init /etc/init.d/a51-panel
sudo rc-service a51-panel start
sudo rc-update add a51-panel default
```

Para um servidor completamente sem HUD, não é necessário instalar o painel. Se já estiver instalado, desative apenas o serviço (o Linux e os serviços continuam ativos):

```sh
sudo rc-service a51-panel stop
sudo rc-update del a51-panel default
```

Também é possível manter a função de despertar pelo botão Power usando o modo econômico, que interrompe a renderização e apaga a tela.

Para configurar a cidade e o fuso (opcional):

```sh
sudo a51-panel --configure-city
sudo rc-service a51-panel restart
```

O servidor consulta o Open-Meteo apenas enquanto o relógio está ativo, usando a localização escolhida. Sem internet, usa cache ou informa indisponibilidade.

## Documentação e estrutura

| Arquivo | Conteúdo |
|---|---|
| [docs/features.md](docs/features.md) | Funcionalidades completas, utilidades e o que foi testado |
| [docs/quick-start.md](docs/quick-start.md) | Tutorial visual, passo a passo e controles |
| [docs/build-native.md](docs/build-native.md) | Build, fontes upstream, recuperação e flash |
| [docs/server-readiness.md](docs/server-readiness.md) | Firewall, Docker, bateria e benchmarks |
| [docs/panel-design.md](docs/panel-design.md) | Arquitetura e otimizações do HUD |
| [SECURITY.md](SECURITY.md) | Limitações de segurança e relatos privados |
| [panel/native/](panel/native/) | Código Go do HUD e testes |
| [docs/cpu-profile.md](docs/cpu-profile.md) | Controle adaptativo opcional de CPU, limites, testes e instalação |
| [tools/cpu-profile/](tools/cpu-profile/) | Controlador de clock ARM64, testes e serviço OpenRC |
| [tools/](tools/) | Scripts auxiliares de preparação e diagnóstico |

## Créditos e licenciamento

Projeto independente, não afiliado à Samsung. Baseado em [postmarketOS/Nura](https://postmarketos.org/), [Alpine Linux](https://alpinelinux.org/), [port A51 de ahmedsaed](https://github.com/ahmedsaed/pmos-samsung-a51), [kernel downstream Samsung A51](https://github.com/manoedinata/android_kernel_samsung_a51), [guia original de instalação](https://merope.dev/notes/postmarketos-on-a-samsung-galaxy-a51), [TWRP A51](https://twrp.me/samsung/samsunggalaxya51.html), Go e Open-Meteo.

O código e a documentação originais usam a [licença MIT](LICENSE). Os scripts de patch retêm licenças upstream GPL aplicáveis: veja [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md). **Não são distribuídos firmware proprietário, ROM, imagens de instalação, senhas, chaves, backups ou dados pessoais.** A versão inicial é **somente código-fonte e documentação**; cada usuário prepara o próprio build e usa blobs do próprio aparelho.

Sugestões, relatos de testes em hardware compatível e contribuições são bem-vindos. Em relatos públicos, remova credenciais e dados identificáveis.
