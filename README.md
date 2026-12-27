# Orbe

[![CI](https://github.com/natan33/orbe/actions/workflows/ci.yml/badge.svg)](https://github.com/natan33/orbe/actions/workflows/ci.yml)
[![Licença: MIT](https://img.shields.io/badge/licen%C3%A7a-MIT-blue.svg)](LICENSE)

**Editor de texto para terminal, para ajudar no Windows: fácil como o nano
no Linux, com abas, explorer, tema Dracula e comandos do VS Code.**

O Orbe é um único executável (`orbe.exe` no Windows, `orbe` no Linux),
sem runtime e sem precisar de administrador. Você abre um arquivo direto
do PowerShell, do CMD ou do terminal Linux, edita com abas e atalhos
familiares, salva e sai — sem abrir uma IDE pesada para uma edição rápida.

![Orbe editando de verdade: explorer Ctrl+B, abas e mouse, Ctrl+P, paleta F1, busca no projeto, multicursor Ctrl+D, duplicar e comentar linha, salvar Ctrl+S](docs/orbe.gif)

[Captura em PNG](docs/orbe.png) · [Manual completo](docs/MANUAL.md) · [Smoke no Windows](docs/SMOKE_WINDOWS.md) · [Contribuir](CONTRIBUTING.md) · [Segurança](SECURITY.md)

> **Experimental:** CI roda testes/build em Windows a cada push e um
> smoke manual no Windows 10 online abriu/editou/salvou, mas clipboard
> entre programas, junctions, atalhos do Windows Terminal e instalação
> ainda precisam de teste manual num Windows real. Ainda não tem
> release publicada. Não use como único editor de arquivo importante sem
> cópia de segurança. Veja [Limitações](#limitações).

## O que ele faz

- **Abas** como as do Bloco de Notas do Windows 11: `●` quando há edição
  não salva, fechar aba suja pede salvar/descartar/cancelar, o mesmo
  arquivo não abre em duas abas (nem por symlink/hardlink), e cada aba
  guarda cursor, rolagem e histórico de desfazer. Abas de mesmo nome
  mostram a pasta (`api/main.go` × `web/main.go`) e a barra rola com
  `‹`/`›` quando não cabem todas.
- **Explorer lateral** (Ctrl+B esconde/mostra): árvore de arquivos e
  pastas com ícones por tipo (glyphs de texto inspirados no Material Icon
  Theme; com fonte Nerd Font ficam mais bonitos, sem ela o editor continua
  utilizável), navegação por setas, Enter e mouse, com rolagem quando a
  árvore passa da altura da tela.
- **Abrir arquivo rápido** com Ctrl+P: busca fuzzy por nome, sem
  diferenciar acentos, respeitando `.gitignore`, com **arquivos
  recentes** no topo (marcados com `↺`; sensíveis nunca entram). A
  indexação roda em segundo plano (cancelável ao fechar), então digitar
  não trava em pasta grande. Digitar `>` dentro do
  Ctrl+P (ou apertar F1) abre a **paleta de comandos**, que mostra o
  atalho de cada comando.
- **Buscar nos arquivos do projeto** (Ctrl+Shift+F): texto simples em
  todos os arquivos, respeitando `.gitignore` e pulando arquivos
  sensíveis, binários e maiores que 2 MB.
- **Edição familiar**: desfazer/refazer, copiar/recortar/colar com o
  clipboard do sistema, buscar e substituir em **dois campos**
  (Tab troca, com a contagem de ocorrências antes de confirmar), ir
  para linha, comentar linha ou **seleção de várias linhas** (HTML
  `<!-- -->`, CSS `/* */`, Python `#`, demais `//`), duplicar e mover
  linhas, selecionar tudo e **multicursor
  básico** com Ctrl+D (próxima ocorrência da palavra/seleção, com volta
  ao início do arquivo; digitar e apagar vale para todas e um Ctrl+Z
  desfaz a ação inteira) e **autoindent** no Enter (copia a indentação
  da linha; colar continua inserindo o texto original).
- **Mouse**: clique posiciona o cursor, **duplo clique seleciona a
  palavra, triplo seleciona a linha**, arraste seleciona, roda rola,
  clique na aba troca, `×` ou botão do meio fecha a aba.
- **Tema Dracula** com números de linha e rodapé mostrando
  linha:coluna, linguagem, encoding e LF/CRLF.
- **Terminal sem sair do fluxo** (Ctrl+`): suspende o Orbe e abre o shell
  do sistema (PowerShell no Windows) na pasta do arquivo atual; `exit` volta
  para o editor com as abas intactas.
- **Aviso de mudança externa**: se outro programa — ou um agente de IA —
  mudar o arquivo aberto, o Orbe avisa. Sem edição sua, recarrega
  sozinho; com edição sua, mantém o seu texto e pergunta na hora de
  salvar. Nada é descartado sem você escolher. Ao recarregar, a versão
  anterior fica guardada **só em memória** (teto de 1 MiB, sensível
  fora): na paleta F1, "Diff: versão anterior × atual" mostra o que
  mudou e "Voltar à versão anterior" restaura sem tocar no disco
  (a aba fica não salva até você decidir).
- **Recuperação**: edições não salvas são guardadas fora do projeto e, ao
  reabrir, você pode comparar, restaurar (sem sobrescrever o original)
  ou descartar. Descartar a aba suja apaga a cópia. Arquivo sensível
  não entra no Ctrl+P nem na busca; aberto por link, o rodapé mostra
  `link → destino`; rodando como administrador, o rodapé avisa
  processo elevado.
- **Atalhos remapeáveis** e configuração do usuário em JSON — nunca
  configuração vinda do projeto aberto.

## Instalar no Windows (sem Go, sem administrador)

Quando a primeira release for publicada, a instalação é um comando só no
PowerShell:

```powershell
irm https://raw.githubusercontent.com/natan33/orbe/main/install.ps1 | iex
```

O instalador baixa o `orbe-windows-amd64.exe` (ou `arm64`) da release
mais recente, **confere o SHA-256** publicado ao lado do arquivo e
instala em `%LOCALAPPDATA%\Programs\Orbe`, adicionando essa pasta ao PATH
do usuário. Não precisa de Go instalado nem de permissão de
administrador. Abra um terminal novo e rode `orbe arquivo.py`.

Se o SmartScreen avisar "editor desconhecido", é porque o executável
ainda não tem assinatura digital. Confira o SHA-256 antes de continuar.

Versões `rc` saem como prerelease e não entram no `latest` acima; para
instalar uma versão indicada, baixe o script e passe a versão:

```powershell
irm https://raw.githubusercontent.com/natan33/orbe/main/install.ps1 -OutFile install.ps1
.\install.ps1 -Version v0.1.0-rc.1
```

### Desinstalar

Apague a pasta de instalação e tire ela do PATH do usuário — nada
mais é instalado no sistema:

```powershell
Remove-Item -Recurse -Force "$env:LOCALAPPDATA\Programs\Orbe"
# PATH: Configurações > Variáveis de ambiente do usuário,
# remova a entrada %LOCALAPPDATA%\Programs\Orbe
```

Configuração e recuperação ficam em `%LOCALAPPDATA%\Orbe`
(`config.json` e `recovery\`); apague essa pasta também se quiser
remover tudo. No Linux, apague o binário que você compilou/copiou e,
se quiser, `~/.config/Orbe`.

### Enquanto não há release: compilar

Precisa do [Go](https://go.dev/dl/) instalado:

```powershell
git clone https://github.com/natan33/orbe.git
cd orbe
go test ./...
go build -o dist\orbe.exe .\cmd\orbe
.\dist\orbe.exe arquivo.py
```

## Linux

O Orbe também roda no Linux (é onde ele é desenvolvido e testado hoje).
Ainda não há instalador nem binário pronto para Linux, então compile:

```bash
git clone https://github.com/natan33/orbe.git
cd orbe
go test ./...
go build -o orbe ./cmd/orbe
./orbe arquivo.py
```

Para deixar o comando `orbe` disponível no terminal, mova o binário para
uma pasta do seu PATH, por exemplo `~/.local/bin/orbe`.

## Uso

```text
orbe                  abre uma aba vazia
orbe arquivo.py       abre o arquivo
orbe a.py b.md        uma aba por arquivo
orbe b.md:42          abre já na linha 42
orbe --version        mostra a versão
orbe --help           ajuda rápida
orbe --wait arquivo   espera fechar (Ctrl+Q) e só então retorna:
                      ideal como GIT_EDITOR/EDITOR do git
```

## Atalhos

| Ação | Atalho |
|---|---|
| Abrir arquivo (fuzzy, respeita `.gitignore`) | Ctrl+P |
| Paleta de comandos | F1 (ou `>` dentro do Ctrl+P); primeiro item é a ajuda de atalhos |
| Tecla líder (sequências) | Ctrl+K |
| Explorer mostrar/ocultar | Ctrl+B |
| Salvar / salvar tudo | Ctrl+S ou F2 / Ctrl+K S |
| Nova aba / fechar aba | Ctrl+N / Ctrl+W |
| Aba anterior / próxima | Ctrl+PgUp / Ctrl+PgDn |
| Ir para a aba 1–9 | Alt+1..9 |
| Lista de abas / reabrir aba fechada | Ctrl+K T / Ctrl+K R |
| Desfazer / refazer | Ctrl+Z / Ctrl+Y |
| Copiar / recortar / colar | Ctrl+C / Ctrl+X / Ctrl+V |
| Selecionar tudo | Ctrl+A |
| Multicursor: próxima ocorrência | Ctrl+D (Esc limpa) |
| Buscar / substituir no arquivo | Ctrl+F / Ctrl+H (`buscar=>novo`) |
| Buscar texto nos arquivos do projeto | Ctrl+Shift+F |
| Ir para linha | Ctrl+G |
| Mover por palavra (+Shift seleciona) | Ctrl+←/→ |
| Comentar linha | Ctrl+/ |
| Duplicar linha | Shift+Alt+↓ |
| Mover linha para cima/baixo | Alt+↑/↓ |
| Terminal (suspende o Orbe, abre o shell) | Ctrl+` |
| Sair | Ctrl+Q ou Ctrl+K Q |

Ctrl+S salva sempre: o Orbe desliga o controle de fluxo (XON/XOFF) do
terminal enquanto está aberto e restaura ao sair; F2 é só alternativa.

Tudo funciona só com teclado, e os atalhos são **remapeáveis** na
configuração do usuário (`keybindings`), caso o seu terminal intercepte
algum deles. Detalhes e exemplo de configuração no
[manual](docs/MANUAL.md#configuração-e-atalhos-remapeáveis).

## Linguagens com destaque de sintaxe

Python, HTML, CSS, JavaScript, TypeScript, R, Rust, Go, Shell/Bash,
PowerShell, Markdown, SQL e PHP — detectadas pela extensão do arquivo ou
pelo shebang, coloridas com o tema Dracula (via
[Chroma](https://github.com/alecthomas/chroma)). Arquivos acima de 2 MB
abrem sem destaque, com aviso no rodapé, para não travar a digitação.

## Segurança

Abrir um arquivo nunca executa nada. O Orbe trata conteúdo, nomes de
arquivo e configuração de projeto como dados não confiáveis:

- **Sem rede, telemetria, plugins, hooks ou macros.** O terminal só abre
  por ação explícita sua (Ctrl+`) e roda o shell do sistema, sem comando
  automático vindo do projeto.
- **Workspace Trust**: pasta aberta é restrita por padrão e configuração
  dentro do projeto nunca é lida. Confiar numa pasta é ação explícita
  sua, guardada na sua configuração de usuário.
- **Gravação atômica**: salvar nunca deixa arquivo pela metade; em caso
  de falha, o original e o seu texto são mantidos. Arquivo somente
  leitura, hardlink e mudança externa pedem confirmação antes de gravar.
- **Encoding sem danificar**: UTF-8 (com/sem BOM), UTF-16/32 LE/BE
  (por BOM) são detectados e mantidos ao salvar, junto com CRLF/LF e a
  quebra de linha final. Sem BOM e UTF-8 inválido, assume Windows-1252
  mas só grava após você confirmar; se decode->encode não devolver os
  bytes originais, o arquivo fica somente leitura. F1 tem "Reabrir com
  encoding" (ISO-8859-1, Shift_JIS, GBK, EUC-JP, EUC-KR etc.) e
  "Converter encoding". Salvar sem editar não regrava o arquivo.
- **Arquivos sensíveis** (`.env`, chaves, credenciais): aviso no rodapé,
  sem cópia de recuperação e fora da busca nos arquivos.
- **Sem injeção de escape**: sequências de escape, caracteres bidi
  (Trojan Source) e invisíveis vindos do arquivo são neutralizados na
  exibição, sem alterar o arquivo em disco. Colar insere o texto
  original, nunca como atalho.
- **Clipboard só por ação sua**: copiar/recortar grava, Ctrl+V lê, com
  teto de 1 MiB e aviso (sem colar parcial). OSC 52 é opt-in e vem
  desligado.
- Caminhos perigosos (dispositivos como `CON`/`NUL`, Alternate Data
  Streams, traversal por symlink) são recusados; abrir caminho UNC ou
  fora da pasta do projeto pede confirmação.

A especificação completa de segurança está na seção 7 do
[SPEC.md](SPEC.md), e o estado item a item em
[CONFORMIDADE.md](CONFORMIDADE.md).

## Diagnóstico do ambiente: `orbe doctor`

```bash
orbe doctor          # ou: orbe doctor pasta/do/projeto
```

Localiza Python, Node, Go e Git no PATH **sem executar programa
algum** (versão não é consultada, de propósito), avisa PATH com
entrada vazia/relativa/duplicada/inexistente, múltiplas instalações
e — importante — ferramenta resolvida **dentro do próprio projeto**
(shim/venv local mascarando a instalação do sistema). Somente
leitura: não corrige nada sozinho.

## Orbe Admin (somente leitura)

Binário separado, `orbe-admin`, para ver o estado da máquina pelo
terminal sem abrir o editor: CPU, RAM, disco, uptime, load (Linux) e
lista de processos (PID/PPID/estado/usuário/nome — **sem** linha de
comando nem variáveis de ambiente, que podem conter segredo).

```bash
go build -o orbe-admin ./cmd/orbe-admin
./orbe-admin status --processes
```

Sem rede, sem shell, sem executar programas e sem escrever nada: nada de
matar processo, parar serviço/container ou SSH nesta etapa. Campo sem
permissão aparece como `indisponível`. O editor não importa o código do
admin (a CI verifica). Especificação e ameaças em
[ADMIN_SPEC.md](ADMIN_SPEC.md).

## Limitações

- **Experimental e sem release ainda**: a CI roda testes e build em
  `windows-latest` e Ubuntu a cada push, e houve smoke manual no
  Windows 10 online (abrir/editar/salvar, doctor, admin). Falta o
  manual completo num Windows real (clipboard entre programas,
  junctions, atalhos no Windows Terminal/CMD/PowerShell, instalação
  sem admin) antes da primeira release.
- Sem LSP/autocomplete, sem painel Git e sem split de tela.
- Terminal não é painel integrado com PTY: Ctrl+` suspende o Orbe, abre
  o shell e `exit` volta.
- Busca nos arquivos é texto simples (sem regex), com tetos de arquivos
  e resultados e `.gitignore` simplificado.
- Multicursor é básico: Ctrl+D adiciona ocorrências; setas e Esc voltam
  a um cursor só.
- Sem instalador Linux nem pacote winget por enquanto.

## Documentação

- [Manual do usuário](docs/MANUAL.md) — instalar, atalhos, configuração,
  encodings, recuperação, limitações e problemas comuns.
- [Smoke no Windows](docs/SMOKE_WINDOWS.md) — checklist manual para
  validar num Windows real antes de release.
- [Benchmarks](docs/BENCHMARKS.md) — startup/memória, arquivo grande,
  busca e o gargalo do highlight, com números medidos no Linux.
- [SPEC.md](SPEC.md) — especificação do editor (interface, atalhos,
  segurança, arquivos).
- [CONFORMIDADE.md](CONFORMIDADE.md) — o que já está implementado e
  testado, item a item, e as lacunas conhecidas.
- [ROADMAP.md](ROADMAP.md) — plano de evolução filtrado: o que já
  existe, o que vem depois e o que está adiado de propósito.

## Contribuir

Contribuições são bem-vindas — principalmente **teste num Windows real**
(Windows Terminal, PowerShell e CMD): abrir, editar, salvar, copiar e
colar com outros programas, recuperação após fechar à força e os
atalhos da tabela acima. Relate o que quebrar abrindo uma
[issue](https://github.com/natan33/orbe/issues).

Para mexer no código:

```bash
git clone https://github.com/natan33/orbe.git
cd orbe
go vet ./...
GOOS=windows go vet ./...
go test ./...
```

Leia o [AGENTS.md](AGENTS.md) e o [SPEC.md](SPEC.md) antes de mudar
código: toda mudança em caminho/gravação de arquivo precisa de teste de
falha, e nenhuma dependência nova entra sem justificativa.

## Licença

[MIT](LICENSE) © 2026 Natã Silva de Assis.
