# Manual do Orbe

> **Experimental:** CI Windows verde e smoke manual no Windows 10
> online feitos; validação manual completa num Windows real pendente.
> Não use como único editor de arquivo importante sem cópia de segurança.

Editor de texto para terminal, fácil como o nano no Linux, com abas,
explorer, tema Dracula e atalhos familiares do VS Code. Não precisa de
Go instalado para usar o executável pronto, nem de administrador.

## Instalar no Windows (sem admin)

No PowerShell:

```powershell
irm https://raw.githubusercontent.com/natan33/orbe/main/install.ps1 | iex
```

O instalador baixa `orbe-windows-amd64.exe` (ou `arm64`) da release mais
recente de `natan33/orbe`, confere o SHA-256 publicado ao lado do arquivo
e instala em `%LOCALAPPDATA%\Programs\Orbe`, adicionando essa pasta ao
PATH do usuário. Abra um terminal novo e rode:

```powershell
orbe arquivo.py
orbe a.py b.md:42
orbe +42 a.py
orbe --version
```

Se o SmartScreen avisar "editor desconhecido", é porque o executável
ainda não tem assinatura digital. Confira o SHA-256 antes de continuar.

Versão indicada (prerelease `rc` não entra no `latest`):

```powershell
irm https://raw.githubusercontent.com/natan33/orbe/main/install.ps1 -OutFile install.ps1
.\install.ps1 -Version v0.1.0-rc.1
```

Sem release publicada, compile (precisa de Go):

```powershell
go test ./...
go build -o dist\orbe.exe .\cmd\orbe
```

No Linux o binário também roda (`go build -o orbe ./cmd/orbe`), mas ainda
não há instalador Linux pronto.

## Atalhos principais

| Ação | Atalho |
|---|---|
| Abrir arquivo (fuzzy, respeita `.gitignore`) | Ctrl+P (`>` vira paleta) |
| Paleta de comandos / ajuda de atalhos | F1 (primeiro item: "Ajuda: atalhos") |
| Buscar texto nos arquivos do projeto | paleta: "Buscar nos arquivos" |
| Explorer mostrar/ocultar | Ctrl+B |
| Salvar / salvar tudo | Ctrl+S ou F2 / Ctrl+K S |
| Nova aba / fechar aba | Ctrl+N / Ctrl+W |
| Aba anterior/seguinte, ir para aba | Ctrl+PgUp/PgDn, Alt+1..9 |
| Lista de abas / reabrir fechada | Ctrl+K T / Ctrl+K R |
| Desfazer / refazer | Ctrl+Z / Ctrl+Y |
| Copiar / recortar / colar | Ctrl+C / Ctrl+X / Ctrl+V |
| Selecionar tudo | Ctrl+A |
| Multicursor: próxima ocorrência (volta ao início) | Ctrl+D (Esc limpa) |
| Nova linha com autoindent (copia espaços/tabs) | Enter |
| Buscar / substituir no arquivo | Ctrl+F / Ctrl+H (`buscar=>novo`) |
| Ir para linha | Ctrl+G |
| Comentar linha | Ctrl+/ |
| Duplicar linha / mover linha | Shift+Alt+↓ / Alt+↑↓ |
| Terminal (suspende o Orbe, abre o shell) | Ctrl+` |
| Sair | Ctrl+Q ou Ctrl+K Q |

Mouse: clique posiciona, arraste seleciona, roda rola, clique na aba
troca, `×`/botão do meio fecha.

Abrir sem arquivo mostra os atalhos essenciais na primeira tela;
digitar some com eles. F1 abre a paleta com "Ajuda: atalhos" primeiro.

## Como editor do git (`--wait`)

```powershell
$env:GIT_EDITOR = 'orbe --wait'   # PowerShell
git config --global core.editor "orbe --wait"
```

```bash
export GIT_EDITOR="orbe --wait"   # Linux/macOS
export EDITOR="orbe --wait"
```

O processo só retorna quando você fecha tudo (Ctrl+Q ou fechar a
última aba), depois de salvar com Ctrl+S — o git lê a mensagem já
gravada. Aba suja pede salvar/descartar antes de sair; se o salvar
precisar de confirmação (arquivo mudou no disco, somente leitura), a
aba continua aberta até resolver. Sem prompt de recuperação de outra
sessão no caminho do commit.

## Configuração e atalhos remapeáveis

Configuração **do usuário** em JSON
(`%LOCALAPPDATA%\Orbe\config.json` no Windows;
`~/.config/Orbe/config.json` no Linux). Configuração dentro do projeto
nunca é lida: pasta aberta é sempre restrita (Workspace Trust por omissão).

```json
{
  "tabWidth": 4,
  "explorer": true,
  "osc52": false,
  "keybindings": {
    "file.save": "ctrl+shift+s",
    "view.explorer": "ctrl+e"
  },
  "trustedFolders": ["C:\\projetos\\meu-app"]
}
```

- `keybindings`: ID do comando → atalho `ctrl+tecla`, `ctrl+shift+tecla`
  ou `alt+tecla`. Atalho inválido ou já usado por outro comando é
  ignorado. IDs aparecem na paleta (F1) e em `internal/command`.
- `osc52`: desligado por padrão; só ligue se o seu terminal suportar e
  você aceitar que copiar escreva no clipboard via sequência do terminal.
- `trustedFolders`: pastas que você marcou como confiáveis (comando
  "Confiar nesta pasta" na paleta). Mesmo confiável, o Orbe não executa
  nada do projeto: confiança só registra a sua decisão e libera os
  avisos de pasta não confiável.

## Arquivos, encodings e segurança

- UTF-8 (com/sem BOM) e UTF-16/32 LE/BE (por BOM) são detectados e
  preservados ao salvar; CRLF/LF e quebra final também. Abrir e salvar
  sem editar não regrava o arquivo (nem o horário muda).
- Sem BOM e UTF-8 inválido: assume Windows-1252, avisa no rodapé e só
  grava depois que você confirmar ([C] na hora de salvar) — um arquivo
  Shift_JIS/GBK sem BOM cairia nessa interpretação errada. Se a
  conversão de volta não devolver os bytes originais, o arquivo fica
  somente leitura.
- F1 → "Reabrir com encoding: ..." relê o arquivo como ISO-8859-1,
  Shift_JIS, GBK, EUC-JP, EUC-KR, Windows-1252, UTF-8/BOM ou
  UTF-16/32 (com edição pendente, pergunta antes de descartar).
  F1 → "Converter encoding para: ..." troca o encoding de gravação;
  só grava quando você salvar, preservando o fim de linha.
- Caractere sem representação no encoding original: pergunta antes de
  salvar como UTF-8; nunca substitui em silêncio.
- Gravação atômica: falha não deixa arquivo pela metade. Somente
  leitura, hardlink e mudança externa pedem confirmação antes de gravar.
  Antivírus segurando o arquivo por instantes (sharing/acesso negado)
  ganha algumas tentativas curtas antes de desistir; caminho com
  espaços, acentos e caminho longo (>260) no Windows são suportados.
- Arquivo mudado por outro programa/agente de IA enquanto aberto: o
  Orbe avisa. Sem edição sua, recarrega sozinho; com edição sua, mantém
  o seu texto e pergunta na hora de salvar (sobrescrever ou recarregar).
  Nada é descartado sem você escolher. Ao recarregar, a versão anterior
  fica só em memória (máx. 1 MiB; arquivo sensível não guarda cópia):
  F1 → "Diff: versão anterior × atual" mostra as linhas `-`/`+`
  (↑↓ rola, Esc fecha) e F1 → "Voltar à versão anterior" restaura em
  memória, sem gravar — a aba fica não salva e salvar continua sendo
  decisão sua. Dá para voltar de novo (a atual vira a anterior).
- Ctrl+P mostra os arquivos recentes no topo (prefixo `↺`, até 20,
  guardados na configuração do usuário; sensíveis nunca entram).
- Arquivos sensíveis (`.env`, chaves etc.): aviso no rodapé, sem cópia
  de recuperação, fora da busca nos arquivos e do índice do Ctrl+P.
- Aberto por symlink/junction, o rodapé mostra `link → destino` (é no
  destino que o salvar grava). Rodando como administrador, o rodapé
  avisa "processo elevado" — o Orbe nunca pede elevação.
- Recuperação: edições não salvas são guardadas fora do projeto e, ao
  reabrir, você pode comparar, restaurar (sem sobrescrever o original)
  ou descartar. Fechar a aba suja descartando apaga a cópia.
- Highlight desligado acima de 2 MB (aviso no rodapé).
- Nenhum texto externo vai ao terminal sem neutralizar escapes/bidi;
  colar insere o original e só neutraliza a exibição.
- Sem rede, telemetria, plugins ou macros. Terminal só abre por ação
  explícita sua (Ctrl+`) e roda o shell do sistema, sem comando
  automático.

## Diagnóstico: `orbe doctor`

`orbe doctor [pasta]` localiza Python/Node/Go/Git no PATH sem
executar nada (nem `--version`), avisa PATH problemático
(vazio/relativo/duplicado/inexistente), instalações múltiplas e
ferramenta resolvida dentro do projeto (shim/venv local). Não
modifica o ambiente.

## Orbe Admin (somente leitura)

`orbe-admin status [--processes]` mostra CPU, RAM, disco, uptime e
processos (sem argumentos de linha de comando) em texto, no Linux e no
Windows. Não usa rede nem shell e não altera nada na máquina; campo sem
permissão aparece como `indisponível`. Veja [ADMIN_SPEC.md](../ADMIN_SPEC.md).

## Limitações conhecidas

- Sem LSP/autocomplete, sem painel Git, sem terminal integrado com PTY
  (Ctrl+` suspende e abre o shell; `exit` volta).
- Busca nos arquivos é texto simples (sem regex), com tetos de arquivos
  e resultados, respeitando `.gitignore` simples.
- Multicursor é básico: Ctrl+D adiciona ocorrências (com volta ao
  início); digitar/apagar aplica em todas e um Ctrl+Z desfaz a ação
  inteira; setas e Esc voltam a um cursor só. Enter copia a
  indentação da linha (autoindent básico, sem indentar blocos).
- CI (`windows-latest`) prova vet/testes/build; smoke manual no
  Windows 10 online abriu/editou/salvou e rodou doctor/admin. Ainda
  falta manual num Windows real: clipboard entre programas, junctions,
  atalhos interceptados pelo Windows Terminal/CMD/PowerShell e
  instalação sem admin.

## Problemas comuns

- **`orbe` não é reconhecido:** abra um terminal novo (PATH do usuário
  só vale para processos novos) ou rode o caminho completo do `.exe`.
- **Atalho não funciona:** o Windows Terminal pode interceptar; confira
  nas configurações dele ou remapeie em `keybindings`. Ctrl+S salva
  sempre: o Orbe desliga o controle de fluxo (XON/XOFF) do terminal
  enquanto está aberto e restaura ao sair. Se mesmo assim o emulador
  interceptar antes, F2 salva e Ctrl+K Q sai.
- **Ícones estranhos:** são glyphs de texto; sem fonte Nerd Font podem
  aparecer como caixas. O editor continua utilizável.
- **Arquivo mudou no disco:** escolha sobrescrever só se tiver certeza;
  recarregar descarta as suas edições daquela aba.
