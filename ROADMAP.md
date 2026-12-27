# Roadmap do Orbe

Plano de evolução filtrado a partir de uma análise externa ampla
(estilo "competir com Nano e Vim, com produtividade de VS Code").
A filosofia continua a mesma: editor de terminal leve, rápido e
intuitivo para Windows — fácil como o nano no Linux. Recurso que
comprometa leveza, segurança ou simplicidade não entra só porque
está numa lista.

## Já existe (não reimplementar)

- Abas com dedupe por identidade do arquivo (symlink/hardlink não
  duplicam), ● de não salvo, cursor/undo por aba.
- Explorer (Ctrl+B), Ctrl+P fuzzy respeitando `.gitignore`, paleta
  F1, busca nos arquivos (Ctrl+Shift+F) pulando sensível/binário/>2 MB.
- Multicursor Ctrl+D, mouse, tema Dracula, highlight Chroma,
  atalhos remapeáveis na config do usuário.
- Gravação atômica, encoding/CRLF preservados, recovery com
  comparar/restaurar/descartar, aviso de mudança externa (agente de
  IA) sem descartar edição local, Workspace Trust, clipboard do
  Windows com teto, OSC 52 opt-in desligado por padrão.
- CI Windows + Linux, workflow de release por tag com `.exe`
  amd64/arm64 + SHA-256, `install.ps1` sem admin e sem Go, manual.

## Feito nesta rodada

- Undo/redo agrupa a ação multicursor: digitar/apagar em N cursores
  é um passo só de Ctrl+Z/Ctrl+Y (`Buffer.Group`).
- Ctrl+D volta ao início: começar na última ocorrência ou na do
  meio ainda seleciona todas.
- Autoindent básico: Enter copia a indentação (espaços/tabs) da
  linha de cada cursor; colar texto continua inserindo o original.
- Tag `rc` (ex.: `v0.1.0-rc.1`) publica **prerelease** no GitHub
  (não vira `latest`); `install.ps1 -Version v0.1.0-rc.1` instala a
  versão indicada.

## Orbe Admin (binário separado, somente leitura)

Etapa 1 feita: `cmd/orbe-admin status [--processes]` — CPU, RAM, disco,
uptime, load (Linux) e processos sem argumentos/env, sem rede/shell/
execução de programas; editor não importa `internal/admin` (CI verifica).
Ver [ADMIN_SPEC.md](ADMIN_SPEC.md). Dashboard TUI, logs, Docker/serviços,
kill, rede e SSH só em etapas futuras, read-only primeiro e com
confirmação antes de qualquer ação destrutiva.

## Feito na rodada seguinte (com o Claude)

- **Versão anterior + diff da mudança externa**: ao recarregar,
  a versão anterior fica só em memória (teto 1 MiB, sensível fora);
  F1 mostra o diff anterior × atual e volta à anterior sem gravar.
- **Arquivos recentes no Ctrl+P** (topo, `↺`, máx. 20, sem sensíveis).
- **`orbe doctor`**: localiza Python/Node/Go/Git no PATH sem executar
  nada; avisa PATH problemático e ferramenta dentro do projeto.
- **Benchmarks** de startup/memória/busca/arquivo grande medidos no
  Linux em [docs/BENCHMARKS.md](docs/BENCHMARKS.md). Sem perfis de
  recurso ainda: o gargalo medido é o highlight (Chroma) e as cópias
  de string ao abrir/digitar em arquivo grande.

- **Encoding sem danificar** (com o Claude): UTF-32 por BOM antes de
  UTF-16; Windows-1252 assumido somente leitura até confirmar;
  roundtrip decode->encode conferido (mismatch = somente leitura);
  salvar sem editar não regrava; F1 reabrir com encoding
  (ISO-8859-1/Shift_JIS/GBK/EUC-JP/EUC-KR via x/text) e converter
  encoding; recarga/diff/recovery/busca no mesmo encoding; saída de
  `doctor`/`orbe-admin` só ASCII (sem caixinhas no console Windows).

## Meta: melhor que o Vim — para quem, medido como

"Melhor que o Vim" não é ter mais comandos que o Vim (modal, macros,
plugins, 30 anos de ecossistema: nisso o Vim ganha e continuará
ganhando). A meta do Orbe é ganhar do Vim, do micro e do Microsoft
Edit **para o desenvolvedor Windows em PC fraco, com ou sem agente de
IA**, nestes critérios mensuráveis:

| Critério | Vim | micro | Microsoft Edit | Orbe (meta) |
|---|---|---|---|---|
| Aprender sem manual | Não (modal) | Sim | Sim (menus) | Sim: atalhos na 1ª tela, ajuda 1º item do F1 |
| Atalhos VS Code (Ctrl+S/P/D/F) | Não | Parcial | Parcial | Sim, remapeáveis |
| Explorer + fuzzy de arquivos | Plugin | Não (tree é plugin) | Picker | Sim, Ctrl+B/Ctrl+P com `.gitignore` e recentes |
| Revisar o que agente mudou | Plugin | Diff gutter (git) | Não | Diff anterior×atual + voltar sem gravar, sem precisar de git |
| Encoding sem danificar | Bom | Bom | Básico | Roundtrip conferido; dúvida = somente leitura; reabrir/converter |
| Arquivo sensível protegido | Não | Não | Não | Fora de busca/índice/recovery, aviso no rodapé |
| Editor do git (`--wait`) | Sim | Sim | Não documentado | Sim: Ctrl+Q/fechar última aba retorna após salvar |
| Windows 10 e ARM64 | Sim | Sim | Win11 (in-box); ARM64 na release | Win10/11 x64+ARM64, CI nos dois |
| Plugins/macros/LSP | Sim | Lua | Não | Não, de propósito: segurança e leveza |
| Split de tela | Sim | Sim | Não | Ainda não (próximo candidato) |
| Regex substituir com prévia | Sim | Sim | Sim | Ainda não (próximo) |
| Tamanho/RAM | Pequeno | Médio | ~250 KB | ~7 MB, ~11 MB RAM medidos; reduzir é meta, não promessa |

Feito nesta fase: `--wait`/`-w` para `GIT_EDITOR`/`EDITOR` (Ctrl+Q ou
fechar a última aba retorna; salvar que pede confirmação não fecha a
aba), `+linha`, ajuda de atalhos como primeiro item do F1 e na
primeira tela da aba vazia, `smoke.ps1` com fixtures de
encoding/espaços/acentos rodando na CI Windows x64 e ARM64
(`windows-11-arm`).

Metas seguintes para fechar as lacunas da tabela, nesta ordem:
regex com pré-visualização, abas homônimas/roláveis, highlight só do
viewport (arquivo grande), split simples (só se não pesar), duplo/
triplo clique, word wrap. Plugins, LSP e modo Vim continuam fora:
são o que faz o Vim ser o Vim, e o Orbe ganha justamente sem eles.

## Próximo (ordem sugerida)

1. **Teste manual em Windows real** do que a CI não prova (clipboard
   entre programas, junctions, atalhos no Windows
   Terminal/CMD/PowerShell, instalação sem admin; smoke online já
   feito) e só então a primeira release `rc`.
2. Abas com o mesmo nome mostrando a pasta, excesso de abas rolável.
3. **Busca/substituição com regex e pré-visualização** das
   alterações antes de aplicar (arquivo atual primeiro; múltiplos
   arquivos só com prévia e confirmação).
4. Highlight só da região visível (gargalo dos benchmarks).

## Adiado (fora do escopo atual)

Split de tela, painel Git, terminal integrado com PTY/ConPTY, LSP/
autocomplete, Vim mode, plugins/extensões, integração com IA/MCP
dentro do editor e macros de teclado. São os itens que mais pesam
e mais fogem da proposta; só entram com decisão explícita, um por
vez, sem quebrar o editor simples. O Orbe já convive bem com
agentes externos: avisa quando o arquivo muda fora e nunca descarta
a edição do usuário sem escolha dele.
