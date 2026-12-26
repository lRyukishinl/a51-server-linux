# Preparação do servidor — testes e ajustes

## Estado validado no aparelho

Galaxy A51 4G SM-A515F, Linux downstream 4.14.113 ARM64, 8 núcleos, 3572 MiB (~3,49 GiB) de RAM e aproximadamente 109 GiB na partição raiz. Não há dados reais de serviços neste protótipo.

| Teste | Resultado |
|---|---|
| Boot inicial após configurar cgroups | ~3 minutos (udev esperava sondagem de codecs MFC) |
| Boot após regra MFC específica | 49 segundos até SSH, serviços automáticos ativos |
| CPU com HUD em repouso | 1,2% em amostra, antes 8,1% |
| CPU em economia | 0,5% incluindo diagnóstico |
| RAM do sistema (após testes e Docker parado) | 384 MiB usada, 2.890 MiB disponíveis; zRAM não utilizada |
| HUD | 6,5 MiB em economia, sem renderização |
| Wi-Fi 5 GHz, SSH sem compactação, LAN | 202 Mbps A51 → PC, 45,6 Mbps PC → A51 (não é banda de internet) |
| Firewall | Porta de teste local acessível em loopback, bloqueada em USB/LAN; SSH privado continuou funcional |
| Contêineres | Docker 29.10.2, Compose 5.8.1, crun 1.31, cgroup v1, overlayfs, ARM64. |
| Limite de recursos | 64 MiB (67108864 bytes) e 0,25 CPU (25000 microsegundos) confirmados em contêiner |
| Rede Docker | HTTPS externo funcionando, HTTP local em contêiner, publicação limitada ao loopback |
| PostgreSQL sintético | 16.16, 100.000 registros, 8 clientes, 15 segundos SELECT-only, 64.965 transações, 0 falhas, 4347 TPS, latência média 1,84 ms; 51,2 MiB de RAM ao fim do teste |
| Limite de carga | 80%, persistente após reinicialização |

São medições pontuais de laboratório, e o teste PostgreSQL é pequeno o suficiente para ficar em cache. Não equivalem a quantidades garantidas de usuários de um aplicativo real. Não houve teste de carga de produção ou migração de dados.

## Instalação dos componentes opcionais

Instale os pacotes assinados da distribuição, verificando a simulação e os pins do kernel/initramfs antes de continuar:

```sh
sudo apk update
sudo apk add --simulate iptables iptables-legacy docker docker-cli-compose crun
sudo apk add iptables iptables-legacy docker docker-cli-compose crun
```

O kernel não contém nftables. A versão legacy de iptables/ip6tables tornou possível o firewall host real. Portas publicadas Docker podem passar por FORWARD; para implantar os serviços, recomendamos limitar os endereços e usar regras DOCKER-USER apropriadas. O firewall foi validado em LAN; o usuário escolhe como configurar o acesso externo.

```sh
sudo install -Dm755 tools/a51-firewall.sh /usr/local/sbin/a51-firewall
sudo install -Dm755 tools/a51-firewall.init /etc/init.d/a51-firewall
# Antes de ativar, certifique-se de ter console/USB de recuperação.
sudo rc-service a51-firewall start
# Teste SSH por USB e LAN antes de persistir.
sudo rc-update add a51-firewall default
sudo rc-update del nftables default
```

O firewall usa suas próprias chains INPUT IPv4/IPv6, autoriza loopback, conexões estabelecidas, DHCP, ICMP e SSH IPv4 de redes privadas pelas interfaces locais. Não altera políticas de outras chains. Para desfazer: `sudo rc-service a51-firewall stop` e `sudo rc-update del a51-firewall default`.

## Prevenção de suspensão com baixo consumo

Para o dispositivo dedicado e conectado 24h, a trava wake_lock no kernel substitui o polling dinâmico Python do sleep-inhibitor. Confirme suporte:

```sh
sudo install -Dm755 tools/a51-keepawake.init /etc/init.d/a51-keepawake
sudo rc-service a51-keepawake start
cat /sys/power/wake_lock
# Deve conter a51-server-always-on; só então:
sudo rc-update add a51-keepawake default
sudo rc-service sleep-inhibitor stop
sudo rc-update del sleep-inhibitor default
```

Para reverter, reinicie/adicione sleep-inhibitor e pare/remova a51-keepawake. A troca economiza cerca de 17 MiB de PSS do processo Python; a economia real varia.

## Cgroups e contêineres

```sh
sudo sh tools/setup-container-base.sh
sudo reboot
```

O script configura o runtime crun, symlinks locais para iptables legacy, cgroups híbridos sem schedtune v1, hierarquia de memória v1 e limites de log. Não concede o grupo docker a usuários (equivalente a root) e não ativa o daemon automaticamente. O Docker só precisa ser iniciado quando houver carga real.

## Boot rápido

Em um A51 dedicado, udev tenta consultar seis dispositivos de codec Samsung MFC e o firmware multimídia indisponível leva o worker a esperar até 180 segundos. A correção preserva os dispositivos e regras gerais; apenas ignora a sondagem v4l_id desse codec. Não aplicar em modelo diferente ou se for necessário usar codecs de vídeo.

```sh
sudo sh tools/skip-mfc-probe.sh
sudo reboot
```

## Teste de PostgreSQL

```sh
sudo sh tools/test-postgres.sh
```

O teste cria um contêiner PostgreSQL **sem rede**, banco temporário com dados sintéticos e limites de RAM/CPU, executa pgbench e remove o contêiner/volume de teste. Não coloque dados reais no modo trust; ele é usado apenas para o teste isolado. O daemon é parado ao final se o teste o iniciou.

## Segurança e recuperação

- SSH via chave, sem senha, sem root remoto e vinculado ao IPv4. Guarde suas chaves privadas fora do Git. Para acesso externo em um kernel arquivado, recomendamos isolamento, túnel e revisão de segurança.
- Mantenha firmware stock oficial, ZIP privado do sistema, backup criptografado da configuração e chaves separadas. Não publique a imagem com blobs ou credenciais.
- Núcleo downstream 4.14 e port arquivado: antes de produção, testar workload real, disco, recuperação/restauração, monitoramento e segurança. Sem dados reais até validação.
- Não reduza agressivamente as reservas de memória do kernel nem execute drop_caches rotineiramente; cache é liberável e ajuda desempenho do banco.

## Verificação local final

Execute `sudo sh tools/a51-check.sh`, que não altera o sistema. Use explicitamente `iptables-legacy` e `ip6tables-legacy` para examinar as regras deste kernel; o executável padrão pode apontar para nftables e falhar.

### Limitação de carga opcional

```sh
sudo install -Dm755 tools/a51-battery-limit.start /etc/local.d/a51-battery-limit.start
sudo /etc/local.d/a51-battery-limit.start
sudo rc-update add local default
```

A leitura de 80% indica o limite configurado no driver, não garante descarga ou carga real. A bateria pode continuar em 100% conectada à alimentação se o carregamento estiver pausado; o downstream apresentou mensagens periódicas do driver de bateria, mesmo com saúde Good. Não altere limites térmicos do kernel; monitorize temperatura, carga física e sinais de desgaste. Use carregador confiável e ambiente ventilado. Não deixe sem supervisão até validar a bateria.

### Resultados da auditoria final (26/12/2026)

- Reinicialização limpa: 44 s até SSH por Wi-Fi; painel, firewall IPv4/IPv6, wake lock, Wi-Fi, SSH e limite de carga (80%) verificados.
- Após boot: 382 MiB de RAM usada, 2962 MiB disponíveis, zRAM sem uso, 101,8 GiB disponíveis no disco.
- PostgreSQL 16.16, 100.000 registros sintéticos: 65.642 transações SELECT-only em 15 s, 0 falhas, 4388,65 TPS, 1,823 ms de latência média e 48,06 MiB de RAM após teste. Teste isolado, não representa carga de produção. Contêiner e volume temporários removidos; daemon Docker e containerd parados.
- Backup da configuração criptografado separadamente, SHA256 e leitura do índice conferidos. O backup e as chaves não são distribuídos com o projeto.
- Script de preparação do initramfs testado para aplicação correta, repetição idempotente e rejeição de versão incompatível sem alteração. Scripts shell passaram em validação sintática.

- Após a reinicialização, teste HTTP local descartável respondeu em loopback; acesso LAN à mesma porta foi bloqueado e a porta de teste foi encerrada. Chrony sincronizou normalmente após a rede subir.
- O kernel downstream imprime um diagnóstico hexadecimal durante a montagem da partição de boot sem journal, e o initramfs pode pedir e2fsck antes de redimensionar uma raiz já totalmente expandida. A partição /boot foi desmontada temporariamente, examinada com e2fsck -fn (somente leitura, código 0, cinco passes) e remontada; estava limpa. O superbloco da raiz reportou estado limpo, sem contador de erros, montada rw; não foi executado fsck na raiz montada. Não force reparo de partição ativa.
