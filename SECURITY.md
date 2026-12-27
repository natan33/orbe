# Segurança

O Orbe é um editor local: **sem telemetria, sem rede e sem conta**.
Ele só lê e grava os arquivos que você abre, a configuração do seu
usuário e cópias de recuperação de edições não salvas (fora do
projeto, em `%LOCALAPPDATA%\Orbe\recovery` no Windows).

## Relatar uma vulnerabilidade

Abra uma issue no GitHub **sem** incluir segredos, arquivos pessoais
nem um passo a passo que exponha outras pessoas; descreva o efeito
(perda/corrupção de arquivo, execução inesperada, vazamento para o
terminal) e a versão/commit. Se o relato precisar de detalhe
sensível, peça na issue um canal privado antes de publicar o detalhe.

## O que o Orbe promete

- Gravação atômica: o original só é trocado depois que o novo
  conteúdo está gravado; falha no meio preserva uma cópia e avisa.
- Encoding e fim de linha preservados; na dúvida, somente leitura
  até você confirmar — nunca converter em silêncio.
- Texto de arquivo não vai ao terminal sem neutralização de
  controles/bidi (exibição), sem alterar o conteúdo salvo.
- Arquivos sensíveis (ex.: `.env`, chaves) ficam fora do Ctrl+P, da
  busca no projeto, do diff e da recuperação.
- Configuração só do usuário, nunca do projeto aberto; pasta não
  confiável roda restrita até você confiar nela (F1).
- `orbe doctor` e `orbe-admin` são somente leitura: não executam
  programas, não matam processos e não mostram linha de comando nem
  variáveis de ambiente de outros processos.
- OSC 52 (clipboard pelo terminal) desligado por padrão.

## Limites honestos

- Executável ainda **sem assinatura digital**: o SmartScreen pode
  avisar "editor desconhecido". Confira o SHA-256 publicado na
  release antes de executar.
- Ainda não há release publicada nem smoke manual completo em
  Windows real; trate como experimental e mantenha cópia de
  segurança de arquivo importante.
- Quem já tem acesso à sua conta/sessão pode ler seus arquivos e as
  cópias de recuperação; o Orbe não é um cofre.
