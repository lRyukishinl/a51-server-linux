# Controle adaptativo opcional de CPU (A51)

O serviço **a51-cpu-profile** limita dinamicamente o clock máximo das duas políticas cpufreq do Galaxy A51 4G SM-A515F (Exynos 9611). É independente do HUD e de qualquer aplicação hospedada. Não é necessário instalá-lo para usar o servidor. O código está em [tools/cpu-profile/](../tools/cpu-profile/).

## Compatibilidade e precauções

Versão experimental, testada em um único aparelho com o kernel downstream 4.14.113. A implementação verifica o modelo da device tree (Samsung A51 / Exynos9611), a topologia 0–3/4–7, frequências disponíveis, limites nativos, mínimo atual e sensores **antes de qualquer escrita**. Outras variantes, especialmente o A51 5G, não são suportadas. Se a validação falhar, não tente contorná-la.

O código mantém o governor existente (schedutil no aparelho testado), clocks de fábrica e a proteção térmica nativa. **Não faz overclock, undervolt, altera parâmetros de bateria, desativa sensores ou substitui o controle térmico do kernel.** Os limites abaixo são escolhas conservadoras do projeto, não especificações certificadas da Samsung nem garantias absolutas de temperatura física. O controlador toma decisões a cada 500 ms; temperatura pode subir entre amostras. A precisão dos sensores do aparelho não foi calibrada de forma independente. A bateria envelhecida e o uso contínuo exigem ventilação, observação, alimentação apropriada e possibilidade de desligamento seguro. Não faça testes que forcem sobreaquecimento, desligamento térmico ou carga extrema deliberada.

O instalador não habilita nada automaticamente. Não execute dois controladores de clock concorrentes. Há trava exclusiva de instância e a opção somente leitura --check; este comando não toca nos clocks. Se já tiver outro controlador instalado, faça inventário e preserve a configuração de recuperação antes de tentar uma substituição.

## Política v3

- Amostra temperatura máxima dos sensores BIG, LITTLE, G3D e ISP do chip; monitora bateria separadamente (usa também o sensor de alimentação quando válido) e dispositivos nativos de resfriamento de CPU.
- Aumenta um estágio por vez sob demanda (CPU total ≥35% ou núcleo individual ≥85%), após aproximadamente 10 s de margem térmica, respeitando os clocks de fábrica. Não força aumento quando o kernel indica resfriamento ativo.
- Após inatividade, volta gradualmente ao estágio econômico 2 (até 1,118 GHz LITTLE e 1,248 GHz BIG).
- Busca margem abaixo de aproximadamente 60°C de chip. A redução começa mais cedo em estágios altos/elevação rápida. Em 63°C reduz dois estágios; na leitura de 65°C, bateria ≥39°C, sensor inválido ou resfriamento nativo ativo, seleciona imediatamente o estágio mínimo de emergência (até 0,806/0,936 GHz). São tetos de frequência, não garantia de que a temperatura ficará abaixo do limiar.
- Bateria ≥37,5°C restringe o teto ao estágio 1; só eleva frequência com bateria abaixo de 36,5°C. Uma leitura de clock indisponível impede aumentar o outro grupo. O kernel continua com suas proteções mesmo se o serviço falhar.
- Mantém o controle dos clocks mínimos e atuais no kernel; escreve apenas em scaling_max_freq. O estado JSON em /run/a51-cpu-profile/status.json é atualizado a cada 5 s. Os campos little_cap_khz e big_cap_khz são os tetos desejados; actual_little_khz e actual_big_khz são os tetos lidos de volta do kernel, **não o clock instantâneo**. HUD e Manager exibem atual (scaling_cur_freq) e limite (scaling_max_freq) separadamente.

| Estágio | LITTLE (GHz) | BIG (GHz) |
|---:|---:|---:|
| 0 (emergência) | 0,806 | 0,936 |
| 1 | 1,053 | 1,144 |
| 2 (econômico) | 1,118 | 1,248 |
| 3 | 1,222 | 1,352 |
| 4 | 1,326 | 1,508 |
| 5 | 1,456 | 1,664 |
| 6 | 1,638 | 1,768 |
| 7 | 1,742 | 1,898 |
| 8 | 1,742 | 1,976 |
| 9 | 1,742 | 2,080 |
| 10 | 1,742 | 2,184 |
| 11 (máximo nativo) | 1,742 | 2,314 |

## Compilar

Go 1.21 ou posterior, Linux ARM64 ou compilação cruzada (sem CGO, apenas biblioteca padrão). Os testes de unidade não escrevem no hardware.

```sh
cd tools/cpu-profile
go test .
CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -o a51-cpu-profile .
```

Para executar os testes em um PC Linux x86-64, use go test com GOOS/GOARCH naturais. Não execute o binário ARM64 no PC sem emulação.

## Instalação opcional no próprio A51

Copie por SSH o executável ARM64 e a51-cpu-profile.init. Confirme que não há outra instância ativa e faça primeiro a verificação somente leitura:

```sh
./a51-cpu-profile --check
```

Se o comando falhar, **pare aqui**. Se passar e você escolher usar o controlador, instale como root (não sobrescreva uma configuração existente sem backup):

```sh
sudo install -m 0755 a51-cpu-profile /usr/local/sbin/a51-cpu-profile
sudo install -m 0755 a51-cpu-profile.init /etc/init.d/a51-cpu-profile
sudo rc-service a51-cpu-profile start
sudo rc-service a51-cpu-profile status
cat /run/a51-cpu-profile/status.json
```

OpenRC valida a compatibilidade antes de iniciar e limita a política de reinício automático. Após verificar o serviço e o efeito na sua carga normal, habilite a partida automática somente se desejar:

```sh
sudo rc-update add a51-cpu-profile default
```

Para parar o serviço e remover a inicialização automática:

```sh
sudo rc-service a51-cpu-profile stop
sudo rc-update del a51-cpu-profile default
```

Com --restore-on-exit, o serviço só tenta recuperar os tetos encontrados ao iniciar se as leituras estiverem válidas, chip abaixo de 45°C, bateria abaixo de 36,5°C e resfriamento nativo inativo. Se não estiver frio ou houver falha de leitura, conserva reduções prudentes; não aumente limites manualmente para contornar a proteção. Quando o aparelho estiver frio, uma reinicialização normal sem o serviço habilitado normalmente reaplica os limites padrão do kernel. Verifique status e clocks no seu sistema antes de continuar; não altere proteções térmicas do kernel.

## Medições de laboratório

O perfil v3 de referência foi avaliado em 27/12/2026, em um único A51, com carga sintética distribuída pelos oito núcleos por 60 s: CPU total atingiu 100%, os tetos chegaram a 1,222/1,352 GHz (LITTLE/BIG), temperatura de chip informada chegou a 58°C e manteve aproximadamente 57°C no trecho final; bateria aproximadamente 28,9°C e sem resfriamento nativo ativo no trecho registrado. Não houve overclock. Essa é uma amostra curta, não uma promessa de desempenho 24/7, temperatura máxima ou capacidade em número de usuários. Não se verificou sustentação dos oito núcleos no clock de fábrica máximo simultaneamente. O perfil publicado conserva as regras térmicas v3 e adiciona verificações de compatibilidade e falha de leitura; essas guardas adicionais passaram em testes simulados e compilação ARM64, mas esta versão de publicação não foi ativada no aparelho.

Os próprios serviços e ambiente, inclusive qualidade de rede, acesso a disco e aplicativo, determinam capacidade real. Mais clock não significa necessariamente mais usuários. Meça sua carga normal, latências e temperaturas e prefira comportamento térmico estável.
