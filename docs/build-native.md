# Build e instalação nativa: SM-A515F

Este registro descreve o build validado em 26/12/2026. Não se aplica ao A51 5G, a outros SoCs ou versões de aparelho. Leia o [guia upstream](https://merope.dev/notes/postmarketos-on-a-samsung-galaxy-a51) e consulte o estado atual das ferramentas antes de repetir.

## Base e versões

| Componente | Versão usada |
|---|---|
| pmbootstrap | 3.12.1, commit `ff954a63c7a5ead5045150f5a79f035259512df2` |
| pmaports | edge, commit `78e02f370c4e90f53e11fc3d728e3c67fdbaeab6` |
| Correções de port upstream | [pmos-samsung-a51](https://github.com/ahmedsaed/pmos-samsung-a51), commit `e3455d8ef8448cca48d70da207968447c00dd5b9` |
| Kernel downstream | `4.14.113-r3` (fonte `c8dd4c096e0ba7b7cbdb6eb2ea6c7affd006198b`, projeto android_kernel_samsung_a51) |
| Device package | `device-samsung-a51-5-r2` |
| Firmware | `firmware-samsung-a51-1-r1`, blobs obtidos do próprio dispositivo |
| Recovery installer | `postmarketos-android-recovery-installer-1.0.7-r3` |
| Initramfs | `postmarketos-initramfs-3.12.9-r1`, com correção 4K |
| Base | Nura/postmarketOS edge, Alpine, OpenRC, interface console |
| TWRP | 3.7.1_12-0-a51, pacote oficial contendo recovery.img + vbmeta.img |

## Preparação

Use uma VM ou distribuição Linux dedicada para build; não misture chroots da produção. Ferramentas: git, python3, ca-certificates, openssl, curl, file, qemu-user-static, binfmt-support, kpartx, parted, unzip. O primeiro build usa vários GB de disco e compila o kernel. O uso de duas tarefas simultâneas reduziu pressão de RAM do PC.

1. Clone as fontes dos commits acima, usando um diretório de trabalho isolado.
2. Siga as opções do guia upstream: edge, samsung-a51, console, OpenRC, usuário próprio, pacotes htop,nano,chrony.
3. Aplique as sete correções upstream, respeitando o licenciamento e a versão exata. Elas tratam toolchain clang, compactação gzip do initramfs, MBR em unidades de 512 bytes no armazenamento físico de 4 KiB, loop sem direct I/O incompatível, opções de kernel para contêineres, zRAM lzo-rle e metadados de módulos.
4. Se APKINDEX contiver o campo `p:` (provides) repetido, a correção local `tools/patch-apk-index.py` agrega somente esse campo e conserva erro para duplicatas de campos escalares. Não desative verificação de assinatura.
5. Se a receita upstream do firmware não estiver disponível, use os arquivos de **seu próprio dispositivo** (antes de apagar Android): `/vendor/etc/wifi/mx`, `mx140.bin`, `mx140_wlan.hcf`, `mx140_wlan_sw.hcf`. Em uma receita local, preserve a pasta de instalação prevista pela receita e gere SHA512 dos arquivos locais. Não redistribua os blobs.
6. A versão corrente do initramfs deve ter o patch correspondente; a receita 3.12.5-r1 ficou atrás da versão 3.12.9-r0 e o build a ignorava. Para 3.12.9-r0, use `tools/patch-initramfs-3.12.9.py` no diretório da receita antes de copiar para pmaports, que cria r1 e atualiza o SHA512.
7. Compile explicitamente para aarch64:

```sh
pmbootstrap -j 2 build postmarketos-android-recovery-installer --arch aarch64
pmbootstrap -j 2 build linux-samsung-a51 --arch aarch64
pmbootstrap -j 2 build firmware-samsung-a51 --arch aarch64
pmbootstrap -j 2 build postmarketos-initramfs --force --arch aarch64
pmbootstrap -j 2 build device-samsung-a51 --force --arch aarch64
```

O repositório edge é móvel. Em 26/12/2026, o espelho padrão Alpine oferecia Python 3.15, mas três pacotes ainda exigiam 3.14; um espelho oficial sincronizado com o Python 3.14.11 resolveu a montagem. Verifique `apk policy` e a versão dos componentes, sem misturar assinaturas inválidas ou forçar dependências.

8. Gere o arquivo *recovery-flashable* sem gravar nenhum dispositivo:

```sh
pmbootstrap -j 2 install --android-recovery-zip --recovery-install-partition=userdata
```

Escolha senha exclusiva e forte, nunca reutilize senhas reais. Confirme `unzip -t`, SHA256 e o conteúdo do rootfs (kernel, initramfs e device package nas versões locais, boot.img presente). Não distribua o ZIP contendo firmware proprietário e contas de instalação.

## Flash

- Prepare e verifique um firmware stock oficial do mesmo modelo/binário do aparelho. Desbloqueie via procedimento oficial Samsung, com confirmação física; o aparelho é apagado e Knox pode ser afetado. Inicie Android uma vez, confirme OEM desbloqueado. Não ignore FRP ou qualquer trava de conta.
- Baixe o [TWRP oficial do A51](https://twrp.me/samsung/samsunggalaxya51.html). Leia as instruções do fabricante do recovery sobre AVB, modelo e compatibilidade. Neste aparelho foi usado o par oficial recovery.img + vbmeta.img do pacote TWRP, sem reparticionar o disco, e boot direto no recovery. Confirme a tabela PIT somente em modo de leitura antes de gravar.
- Com TWRP, Advanced → ADB Sideload, sem selecionar limpeza. O instalador já cria subpartições *dentro de USERDATA*; não grave `super` nem `system`.
- Se o instalador falhar na criação de mapper porque TWRP montou `/data`/armazenamento Android, não reinicie para Android: reinicie somente TWRP, confira ausência de montagem em `/data` e `/sdcard`, repita sideload. A segunda tentativa teve sucesso após o reboot de recovery. O log `/tmp/recovery.log` deve informar Installation done e retorno 0, independentemente da porcentagem ADB (pode terminar em 49%).
- Aguarde o primeiro boot. Rede USB nativa usa 172.16.42.1; no PC, configure **somente o adaptador USB/RNDIS** com 172.16.42.2/24, sem gateway. Conecte SSH e valide versão do kernel, RAM, disco, Wi-Fi, temperatura, zRAM e serviço.
- Configure Wi-Fi com NetworkManager, MAC estável e economia Wi-Fi desativada se for dedicado a servidor. Preferir chave SSH, desativar autenticação por senha e root após confirmar chave, manter SSH restrito às redes e usuários autorizados.
- Fixe os pacotes de boot usados (initramfs e kernel); uma atualização inadimplente de edge pode impedir novo boot. Confirme a simulação antes de aplicar. Remova o marcador `/in-pmbootstrap` somente após confirmar boot e pacotes corretos.
- O kernel não possui nftables. Instale o pacote assinado iptables-legacy, verifique o backend legacy e siga [a preparação do servidor](server-readiness.md) para o firewall host. A configuração inicial foi validada em LAN. Para acesso externo, revise a segurança dos serviços, do Docker e da rede.
- Controle de carga `/sys/class/power_supply/battery/batt_full_capacity` permite limitar a 80% no modelo testado, com script OpenRC opcional. Monitorize temperatura, bateria física e alimentação antes de deixar ligado 24/7.

## Critérios de aceite

Boot nativo confirmado com `uname -a`, memória, armazenamento, zRAM; SSH USB e Wi-Fi por chave, IP LAN, modo econômico com tela apagada e servidor acessível; validação visual/touch, brilho e rotação, clima local, reboot controlado e recuperação stock. **Não trate esta lista como teste de disponibilidade de produção.**
