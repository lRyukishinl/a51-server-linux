# Tutorial de instalação, configuração e uso

> **Antes de tudo:** esta versão experimental foi validada somente no Samsung Galaxy A51 4G SM-A515F com 4 GB de RAM / 128 GB. Desbloquear o bootloader e instalar outro sistema pode apagar dados e modificar Knox permanentemente. Não é uma ROM pronta; use o [guia de build nativo](build-native.md) e mantenha firmware stock oficial do mesmo modelo/binário para recuperação. Não ignore travas de conta ou FRP.

## 1. Preparação e instalação do Linux

- Reserve um PC para compilar e administrar o servidor, com Linux/VM Linux e ADB.
- Faça backup do aparelho e obtenha os arquivos proprietários necessários **do próprio aparelho antes de apagar Android**.
- Confira modelo, firmware, bootloader e recovery. Siga a [documentação de build](build-native.md) para os commits e patches validados, obtenha TWRP oficial compatível e gere o ZIP de instalação local.
- Desbloqueie o bootloader pelo procedimento oficial; depois faça o flash via TWRP/ADB Sideload conforme o guia. Aguarde a confirmação de instalação e o primeiro boot.
- **Não baixe nem grave imagens de outro modelo.** O repositório não fornece uma ROM ou ZIP universal.

## 2. Primeiro acesso via USB

Conecte o telefone por cabo USB de dados. O A51 apresenta uma interface de rede USB. Configure **somente o adaptador USB/RNDIS** do PC com IP `172.16.42.2`, máscara `255.255.255.0`, sem gateway e sem alterar o adaptador principal da internet.

Use a conta que criou durante o build:

```sh
ssh SEU_USUARIO@172.16.42.1
uname -a
free -m
df -h /
```

Prefira autenticação com chave SSH própria (não reutilize senhas). No PC:

```sh
ssh-keygen -t ed25519 -f ~/.ssh/a51_server_ed25519
ssh-copy-id -i ~/.ssh/a51_server_ed25519.pub SEU_USUARIO@172.16.42.1
ssh -i ~/.ssh/a51_server_ed25519 SEU_USUARIO@172.16.42.1
```

O comando `ssh-copy-id` depende do cliente; no Windows, pode ser usado via WSL. Confirme a identidade/host key do seu aparelho antes de aceitar. Só desative acesso por senha/root depois de testar a chave em uma segunda sessão. Guarde a chave privada e as credenciais **fora do Git**.

## 3. Conectar à rede local

No Linux do A51:

```sh
nmcli device wifi list
sudo nmcli --ask device wifi connect "NOME_DA_SUA_REDE"
ip -4 -brief address
```

Escolha 5 GHz se houver sinal estável. O parâmetro `--ask` permite inserir a senha sem incluí-la no comando. Teste SSH ao endereço Wi-Fi exibido; depois o cabo USB pode servir apenas para energia. Para rede dedicada, procure isolamento no roteador sem remover o caminho de recuperação via USB.

Configure o firewall conforme [Preparação do servidor](server-readiness.md). Para acesso externo, recomendamos um túnel autenticado, mantendo o banco de dados restrito e avaliando o isolamento de rede. Um serviço publicado do Docker pode passar por regras de encaminhamento; bind em loopback e regras específicas precisam ser conferidos.

## 4. Instalação opcional do painel

O A51 Server Linux não depende de interface gráfica. Se quiser operar apenas por SSH/console, pule esta etapa.

Se instalou o HUD e quiser deixar o servidor sem ele:

```sh
sudo rc-service a51-panel stop
sudo rc-update del a51-panel default
```

Isso desativa o HUD, não o restante do servidor. Para manter o botão Power disponível e liberar o máximo de recursos sem parar o serviço, use o modo econômico.


No PC Linux ARM64/em ambiente de compilação cruzada com Go 1.27.5:

```sh
git clone https://github.com/lRyukishinl/a51-server-linux.git
cd a51-server-linux/panel/native
go mod download
CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -ldflags="-s -w" -o a51-panel .
scp a51-panel a51-panel.init SEU_USUARIO@172.16.42.1:~/
```

No A51:

```sh
sudo install -Dm755 ~/a51-panel /usr/local/bin/a51-panel
sudo install -Dm755 ~/a51-panel.init /etc/init.d/a51-panel
sudo rc-service a51-panel start
sudo rc-update add a51-panel default
```

Se o painel já está instalado, um novo build pode ser copiado e instalado com o serviço parado, seguido de reinicialização do serviço. Preserve o binário anterior para rollback. O HUD não substitui o SSH nem os consoles de recuperação.

## 5. Controles e quatro painéis

| Ação | Como usar |
|---|---|
| Monitor, relógio, rede ou saúde | Toque na aba ou Volume + |
| Alternar orientação | Toque em Orientação ou pressione Volume - (paisagem esquerda, direita e retrato) |
| Brilho | Botões − / + na barra superior |
| Economia manual | Botão Modo econômico ou Power |
| Relógio em tela cheia | Escolha Relógio; um toque mostra os controles por 10 s |
| Reiniciar ou desligar | Toque no botão e confirme no diálogo |

![Monitor](screenshots/monitor.png)

O monitor exibe RAM usada, RAM total e MemAvailable (RAM estimada disponível pelo kernel). MemAvailable não é simplesmente total subtraído de usada: parte da RAM é reservada.

### Falta de energia

O HUD detecta alimentação externa real (USB, tomada ou carregamento sem fio quando suportado), não apenas o número de porcentagem da bateria. Quando o cabo perde energia, a tela apaga automaticamente e o servidor continua ativo. Pressione Power para ver o HUD temporariamente por 30 segundos; outro toque no Power o apaga antes. Ao voltar a alimentação, a tela retorna ao modo que tinha sido escolhido quando estava conectado. O modo econômico manual permanece manual.

A proteção de 80% é opcional; ver [Preparação do servidor](server-readiness.md). O limite não descarrega uma bateria que já estava em 100%. A condição de alimentação, não a corrente de carga, controla a tela. Não deixe um aparelho antigo sem supervisão até verificar bateria, temperatura, carregador e ventilação.

## 6. Cidade e relógio

```sh
sudo a51-panel --configure-city
sudo rc-service a51-panel restart
```

Digite sua cidade e escolha o resultado correto. O clima é opcional; o A51 não precisa transmitir GPS. A cidade e fuso ficam em `/etc/a51-panel/config.json` e preferências em `/var/lib/a51-panel/state.json`. Esses arquivos são locais e não devem ser enviados a repositórios.

![Relógio](screenshots/clock.png)

## 7. Verificação, Docker e PostgreSQL

Para a inspeção local somente leitura, copie os scripts ao A51 (ou clone o repositório no dispositivo) e execute na raiz do projeto:

```sh
sudo sh tools/a51-check.sh
```

Os passos opcionais para Docker, Compose e firewall estão em [Preparação do servidor](server-readiness.md). Depois de preparar e reiniciar os cgroups, pode rodar um ensaio isolado:

```sh
sudo sh tools/test-postgres.sh
```

O teste não abre portas nem usa dados reais, cria uma base temporária e a remove ao terminar. Não use autenticação trust fora desse laboratório. Não inicie Docker sem necessidade.

## 8. Desligamento e recuperação

Use o botão **Desligar** com confirmação, ou `sudo poweroff` via SSH. Para reiniciar, use botão **Reiniciar** ou `sudo reboot`. Evite desconectar energia enquanto houver gravações. Faça backup criptografado das configurações, chaves, arquivos importantes e banco; guarde cópia fora do telefone e confirme uma restauração em ambiente de teste.

Para voltar ao Android, use o firmware stock oficial exato do aparelho e o procedimento de recuperação do fabricante. O desbloqueio/Knox pode não ser reversível. Para relatar um problema, informe versão, variante, logs sanitizados e passos, sem chaves, IP privado ou senhas.

**Próximas etapas:** [métricas reais](server-readiness.md), [arquitetura do HUD](panel-design.md) e [segurança](../SECURITY.md).
