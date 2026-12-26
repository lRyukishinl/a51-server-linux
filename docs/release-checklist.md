# Checklist antes de disponibilizar o projeto

## Estado: versão experimental, validada em LAN

- Modelo validado: Galaxy A51 4G SM-A515F, 4 GB/128 GB. Outros modelos não testados.
- Build do kernel e instalação concluídos no aparelho de teste. Não existe instalador universal ou download de ROM neste repositório.
- Código do painel, scripts e instruções podem ser revisados sem acesso ao aparelho original.
- O kernel downstream 4.14 usa código antigo. O ambiente de implantação fica a critério do usuário; recomendamos avaliação de segurança para serviços externos.
- Dados de clima requerem acesso a um serviço externo; localização configurada voluntariamente pelo usuário. Os arquivos de configuração e chaves permanecem locais.
- A versão de origem é experimental; não há suporte garantido, teste de endurance de 24h ou validação em outros telefones.
- Antes de publicar: confirmar o conteúdo do histórico Git. Código original MIT; patch helpers sob as licenças upstream indicadas em THIRD_PARTY_NOTICES.md. Não publicar firmware, imagens de boot ou ROM, senhas, chaves, dados pessoais, backups nem localização real.
- Para instalar: leia primeiro as advertências em [Build nativo](build-native.md), prepare recuperação stock, faça backup e confirme o modelo. Desbloquear o bootloader pode apagar dados/afetar Knox.
- Antes de hospedagem real: backups com teste de restauração, mínimo de serviços expostos, revisão de atualização de segurança, teste de carga e temperatura sob ambiente real, continuidade de energia e rede.
