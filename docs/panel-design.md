# Painel local A51 Server Linux

## Arquitetura
- Aplicação Go ARM64 desenhada diretamente em framebuffer Linux de 32 bits, sem servidor X/Wayland, sem engine 3D e sem servidor HTTP próprio.
- Render lógico 1200 × 540 em paisagem ou 540 × 1200 em retrato, ampliado para o framebuffer. Cada orientação transforma também coordenadas de toque.
- Fontes Go, gráficos e ícones desenhados por código. Fundo de grade escura e verde neon inspirado no conceito aprovado.
- Leitura de `/proc/stat`, `/proc/meminfo`, `/proc/uptime`, `statfs`, `/sys/class/net`, `/sys/class/thermal`, `/sys/class/power_supply`, tabela de sockets TCP. Sem consultas pesadas de processos a cada frame.

## Hubs
1. **Monitor**: CPU e histórico, RAM/zRAM, disco, rede em Mbps, IP, SSH, bateria e temperatura.
2. **Relógio**: horário e data no fuso configurado, clima e previsão local (Open-Meteo), resumo CPU/RAM/IP.
3. **Rede**: gráfico RX/TX, interface, endereço IP, sinal quando disponível e volume transferido.
4. **Saúde**: temperatura de sensores, bateria, estado de carga, limite, memória livre, zRAM e uptime.

## Controles e persistência
- Toque nos quatro hubs ou use Volume +; toque em Girar ou Volume − para inverter a orientação.
- Brilho −/+ altera somente a iluminação LCD e salva preferência.
- Power ou Modo Econômico: libera o framebuffer e interrompe a renderização. Mantém apenas um pequeno processo para receber a próxima tecla de Power. Não interfere no sistema e no SSH.
- Reiniciar/desligar exige confirmação explícita por toque, com expiração. Usa reboot/poweroff do sistema.
- Estado salvo em `/var/lib/a51-panel/state.json`, localização em `/etc/a51-panel/config.json`. Não versionar esses arquivos.
- Localização por terminal: `sudo a51-panel --configure-city`; escolha a cidade encontrada e reinicie o serviço.
- Se o acelerômetro downstream não fornecer dados (o SM-A515F testado retornou erro ao ler raw_data), use rotação manual. Não prometer rotação automática.
- Sinais administrativos: SIGUSR1 alterna a tela, SIGUSR2 desperta. Nenhum deles reinicia ou desliga o sistema.

## Evidência do protótipo
- TWRP e sideload confirmados no aparelho; Linux 4.14.113 ARM64, oito núcleos.
- SSH por chave via USB e Wi-Fi, confirmado inclusive após restart; limite de carga 80% persistente.
- Painel de quatro hubs e temperaturas do clima reais, toque/rotação/brilho 100% confirmados pelas preferências persistidas; serviço reiniciou automaticamente após reboot.
- 4 testes executados diretamente no A51: renderização dos hubs, coordenadas de toque, descrição do clima e persistência das preferências.
- O consumo varia com cache e rede; uma amostra do sistema foi 417 MB de RAM, painel gráfico em torno de 12–15 MB. A versão inicial caiu de 10 MB a 6 MB em modo econômico, iluminação desligada.
- Este não é um teste de carga ou certificação de segurança para um servidor de produção.

## Atualizacao sob demanda
O refresher de framebuffer upstream usa repeticao continua (cerca de 60 Hz). O painel chama FBIOPAN_DISPLAY apos desenhar uma imagem, interrompe a rotina continua e restaura o fallback quando necessario. Em teste no A51, o consumo total caiu de 8,1% para 1,2% com a tela ativa; em economia, 0,5% incluindo a ferramenta de diagnostico, HUD ~6,5 MB de RSS. O modo economico interrompe o refresher e usa FreeOSMemory para liberar paginas do renderer. Fonte: https://github.com/AsteroidOS/msm-fb-refresher.

## Revisao visual
Monitor com graficos de CPU e RAM em escala de 0 a 100%, historico de 64 amostras com atualizacao a cada 5 segundos, e dados operacionais compactos. Hub relogio em tela cheia minimalista, com hora grande, data, clima e resumo de CPU/RAM/disco/bateria/IP. Um toque revela controles por 10 segundos. Cinco testes verificados no dispositivo, incluindo ocultacao das abas no relogio.

## Revisão final do HUD

- Relógio sem segundos, atualização por minuto; telemetria a cada cinco segundos. O framebuffer só recebe os blocos de pixels modificados, inclusive com rotação.
- Disco livre usa os blocos disponíveis ao usuário (Bavail), sem contar reserva do sistema; unidades MiB/GiB e temperatura CPU/bateria separadas.
- Dispositivos de entrada são redescobertos se demorarem no boot; toque secundário e eventos perdidos não devem acionar botões. Reiniciar/desligar exige confirmação que expira ou é cancelada ao girar, trocar hub ou apagar a tela.
- Histórico é reiniciado após pausa longa para não misturar amostras antigas. Indicador LAN ativa não confirma acesso externo à internet.
- Prévia dos quatro hubs usa métricas sintéticas. O HUD medida do relógio após remoção dos segundos: 0,52% CPU total, 0,27% do processo, em uma amostra de 25s.

O desenho de linhas horizontais/verticais e do miolo dos cartões usa preenchimento contínuo, sem repetir milhares de chamadas por pixel. Os algarismos do relógio são rasterizados uma única vez a cada mudança de minuto ou modo. Esse cache é liberado quando o hub é fechado ou a tela apagada.

### Medições finais no SM-A515F

Com brilho máximo, amostras reais do dispositivo (sem carga de aplicação):

| Hub | CPU total | CPU do painel |
|---|---:|---:|
| Monitor | 1,31% | 1,14% |
| Relógio (66 s, cache dos algarismos) | 0,49% | 0,29% |
| Rede | 0,55% | 0,36% |
| Saúde | 0,59% | 0,39% |
| Economia | 0,27% | 0,01% |

Amostras pontuais, não um limite garantido; o monitor com gráficos usa mais CPU que os demais. Em economia, RSS de aproximadamente 5,2 MiB e iluminação em zero, com retorno do painel via sinal administrativo. Dez testes Go passaram no A51; go vet passou na compilação ARM64.

### Recuperação de framebuffer após boot

O getty do console pode inicializar após o serviço OpenRC e limpar a imagem. A versão final verifica o modo gráfico da tty1 e o reassume quando necessário, em até um ciclo de um segundo. Uma checagem esparsa dos pixels de ambas as páginas detecta sobrescrita externa e força um redesenho completo apenas quando necessário. Há também um redesenho integral atrasado depois de abrir o framebuffer. Os outros consoles de recuperação permanecem disponíveis.

O teste de sobrescrita em memória verifica as duas rotações; 11 testes Go passaram no A51. O teste físico forçou KD_TEXT e limpeza da tty, e o HUD voltou sozinho a KD_GRAPHICS com imagem completa confirmada pela leitura do framebuffer.

Novo boot real confirmado em 44 segundos por Wi-Fi, com captura do framebuffer completo (hub Saúde) após inicialização, sem a tela parcial anterior.

### Economia automática na falta de energia

O painel lê o estado online de USB, AC e wireless em sysfs (e usa status explícito da bateria apenas como fallback quando esses sensores não estiverem disponíveis). Não confunde limite de carga/porcentagem com presença da alimentação. Uma mudança precisa de duas leituras consecutivas para evitar alternar a tela por ruído. Sem rede elétrica, a tela apaga e o framebuffer é liberado, mas o servidor permanece ativo. A tecla Power permite uma consulta temporária de 30 s; a preferência manual anterior à falha de energia não é alterada.

Teste físico no aparelho: o responsável desconectou a alimentação e a tela apagou em aproximadamente 5 s; o Power exibiu a tela por 30 s na bateria. O SSH por Wi-Fi continuou acessível; USB reconectado com a tela restaurada, e modo econômico manual mantido ao ser selecionado. Passaram 14 testes Go, incluindo alimentação pausada, debounce, retorno da energia e cancelamento de prévia.

### Reutilização de buffers e texto

O HUD ativo reutiliza dois quadros lógicos e um buffer de linha para escrever segmentos contíguos no framebuffer. Um cache limitado de máscaras de texto evita rasterizar rótulos estáticos em cada amostra. Os buffers e caches são liberados no modo econômico. Testes comparam imagens, toques e regiões alteradas; o modo opcional `--profile-render` registra tempos de renderização, pintura e atualização sem expor uma interface de rede.
