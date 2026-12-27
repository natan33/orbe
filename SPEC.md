# Orbe — Especificação v0.3

## 1. Objetivo
Editor de texto para terminal no Windows, direto como o nano, com abas como o
Bloco de Notas do Windows 11 e atalhos familiares do VS Code.

## 2. Plataforma
- Windows 10 1809+ e Windows 11, x64 e ARM64.
- Windows Terminal (alvo principal), PowerShell 5.1 e 7, CMD.
- Go, um único `orbe.exe`, sem runtime e sem administrador.

## 3. Linha de comando
- `orbe` abre uma aba vazia.
- `orbe a.py b.md` abre uma aba por arquivo.
- `orbe arq:42` abre na linha 42.
- `orbe --version`, `orbe --help`.
- `orbe --wait arquivo` (ou `-w`): modo `GIT_EDITOR`/`EDITOR` — o
  processo só retorna quando o usuário fecha tudo (Ctrl+Q ou fechar a
  última aba), depois de salvar; quem chamou lê o arquivo já gravado.
  Não bloqueia com prompt de recuperação de outra sessão. Fechar aba
  suja salvando só fecha se salvou mesmo (confirmação pendente mantém
  a aba aberta).
- `orbe +42 arquivo` abre na linha 42 (estilo Vim); `--` separa nomes
  que começam com hífen; flag desconhecida é erro (código 2), nunca
  arquivo criado em silêncio.
- `orbe doctor [pasta]`: localiza Python/Node/Go/Git no PATH sem
  executar programa algum; avisa PATH problemático e ferramenta
  resolvida dentro do projeto. Somente leitura.

## 4. Interface
- Topo: abas com nome, `●` quando não salvo. Excesso de abas rola.
- Centro: números de linha e texto.
- Rodapé: linha:coluna, linguagem, encoding, LF/CRLF, mensagens.
- Mouse: posicionar cursor, selecionar, rolar, trocar e fechar abas.
- Tema Dracula: fundo `#282A36`, linha atual `#44475A`, texto `#F8F8F2`,
  comentário `#6272A4`, ciano `#8BE9FD`, verde `#50FA7B`, laranja `#FFB86C`,
  rosa `#FF79C6`, roxo `#BD93F9`, vermelho `#FF5555`, amarelo `#F1FA8C`.

## 5. Navegação e atalhos
Referência: fluidez do OpenCode, atalhos do VS Code. Tudo funciona só com teclado.

| Ação | Atalho |
|---|---|
| Abrir arquivo (fuzzy) | Ctrl+P |
| Paleta de comandos | F1, ou `>` dentro do Ctrl+P |
| Ajuda: atalhos | F1, primeiro item da paleta (Esc fecha) |
| Tecla líder (sequências) | Ctrl+K |
| Salvar | Ctrl+S (ou F2) |
| Nova aba / fechar aba | Ctrl+N / Ctrl+W |
| Aba anterior / próxima | Ctrl+PgUp / Ctrl+PgDn |
| Ir para aba | Alt+1..9 |
| Lista de abas / reabrir fechada | Ctrl+K T / Ctrl+K R |
| Desfazer / refazer | Ctrl+Z / Ctrl+Y |
| Copiar / recortar / colar | Ctrl+C / Ctrl+X / Ctrl+V |
| Buscar / substituir | Ctrl+F / Ctrl+H |
| Ir para linha | Ctrl+G |
| Mover por palavra | Ctrl+setas (+Shift seleciona) |
| Comentar linha | Ctrl+/ |
| Sair | Ctrl+Q (ou Ctrl+K Q) |

Diferença intencional do OpenCode: lá Ctrl+P abre a paleta; aqui abre arquivos,
como no VS Code. Atalhos são remapeáveis e testados nos três ambientes, pois o
terminal pode interceptar alguns. Depois de Ctrl+K, o rodapé lista as opções;
Esc ou 2 s cancelam. Ctrl+S salva sempre (é o padrão): ao abrir, o
Orbe desliga o controle de fluxo do terminal dele — IXON/IXOFF no
Unix, `ENABLE_PROCESSED_INPUT` no console do Windows — para
Ctrl+S/Ctrl+Q chegarem como atalhos em vez de XOFF/XON pausarem a
tela, e restaura o modo capturado ao sair e ao suspender para o
shell (Ctrl+`). Se o terminal não permitir o ajuste, o rodapé avisa.
F2 também salva, Ctrl+K S salva tudo e Ctrl+K Q sai, como alternativas
para emulador que intercepte o atalho antes do Orbe.

### 5.1 Paleta e fuzzy
- Mesma caixa para comandos e arquivos; mostra o atalho de cada comando.
- Correspondência por subsequência; bônus para início de palavra, nome do
  arquivo, trechos contíguos e itens recentes. Sem diferenciar acentos.
- Setas movem, Enter executa, Esc fecha e devolve o foco.
- Indexação em segundo plano, cancelável, com limite de itens e profundidade.
  Ignora `.git`, `node_modules` e o `.gitignore`; não segue links de diretório.

### 5.2 Abas
- Nome, `●` se não salvo, pasta quando houver nomes iguais.
- Fechar aba suja pede: salvar, descartar ou cancelar.
- A aba ativa fica sempre visível; cada aba guarda cursor, rolagem e undo.
- O mesmo arquivo não abre em duas abas.

### 5.3 Mouse e rolagem
- Clique posiciona, arraste seleciona, duplo clique palavra, triplo linha.
- Clique do meio ou em `×` fecha a aba; roda sobre as abas as percorre.
- Roda rola 3 linhas; Shift+roda rola na horizontal.
- "Suave" no terminal é por linha: agrupar eventos, redesenhar só o que mudou,
  no máximo 60 quadros/s, sem atraso nem inércia artificial.
- O cursor mantém 3 linhas de margem; rolar não move o cursor.

## 6. Arquitetura
`cmd/orbe` → `ui` → `command` → `buffer`, `fileio`, `syntax`.
`buffer`, `fileio` e `syntax` não conhecem a interface.

- `buffer`: piece table, offsets em bytes, undo/redo, estado "sujo".
  Cursor, seleção e índice de linhas entram na próxima etapa.
- `syntax`: Chroma. Recebe texto e linguagem, devolve trechos com estilo.
- `ui`: tcell. Largura de caracteres (acentos, emoji, CJK) e tabs tratados aqui.
- `command`: `{ID, Título, Atalho, Executar}`, fonte única para teclado e paleta.

## 7. Segurança
Princípio: conteúdo, nomes de arquivo e configuração de projeto são dados não
confiáveis. Abrir um arquivo nunca executa nada.

### 7.1 Permissões
- Roda como o usuário, sem pedir elevação; avisa se for executado elevado.
- Sem rede, telemetria ou atualização automática.
- Não executa plugins, hooks ou macros. Terminal integrado (seção 5.4) só por ação explícita do usuário.
- Arquivo somente leitura abre assim; não altera atributos nem ACLs sozinho.

### 7.2 Workspace Trust
- Pasta nova é **restrita**: ignora configuração do projeto (`.orbe/`).
  Editar e salvar os arquivos continua permitido.
- Confiar é ação explícita, por caminho canônico, guardada em
  `%LOCALAPPDATA%\Orbe`. O projeto não pode declarar a si mesmo confiável.
- Mesmo confiável, configuração de projeto não remapeia teclas, não muda
  regras de segurança e não executa código. Recursos futuros que executem
  algo exigem revisão deste documento.

### 7.3 Arquivos sensíveis
- Padrões: `.env*`, `*.pem`, `*.key`, `*.pfx`, `id_rsa*`, `id_ed25519*`,
  `credentials*`, além de tudo em `.ssh` e `.aws`.
- Aviso no rodapé; sem cópia de recuperação, a menos que o usuário ative
  (e o aviso de fechamento informa isso).
- Conteúdo nunca vai para logs, mensagens de erro ou índice de busca.

### 7.4 Caminhos e path traversal
- O usuário pode abrir qualquer caminho que tenha permissão para ler.
- Caminhos vindos de projeto, recovery ou sessão são canonicalizados e precisam
  ficar dentro da raiz esperada (comparar por componentes, não por prefixo).
- Recusar dispositivos (`CON`, `NUL`, `COM1`, `\\.\`) e Alternate Data Streams.
- Confirmar antes de acessar UNC (`\\servidor\pasta`) vindo de qualquer fonte
  que não seja digitação do usuário.

### 7.5 Symlinks, junctions e hardlinks
- Mostrar o destino real na aba; salvar no destino, sem substituir o link.
- Se o destino sair da pasta do projeto, pedir confirmação.
- Revalidar identidade do arquivo imediatamente antes de gravar.
- Hardlink: avisar que a substituição atômica separa os nomes; perguntar.

### 7.6 Clipboard
- Só por ação explícita: copiar/recortar grava; Ctrl+V lê o clipboard do
  Windows (CF_UNICODETEXT), teto 1 MiB com aviso e sem colar parcial.
  Recortar só apaga após gravação com sucesso no sistema.
- OSC 52 de gravação é opt-in (`"osc52": true` na config do usuário),
  desligado por padrão; nunca OSC 52 de leitura "?".
- Conteúdo do arquivo nunca aciona o clipboard sozinho. Copiar de arquivo
  sensível avisa no rodapé.
- Texto colado é inserido original como texto, nunca atalho (bracketed
  paste); controles/bidi/invisíveis ficam no buffer, neutralizados na
  exibição (7.7), com aviso no rodapé.

### 7.7 Injeção de escape no terminal
- Todo texto não confiável (conteúdo, nomes, erros, paleta, título) passa por
  `safety.Visible` antes de ser desenhado.
- ESC, C0, C1, bidi (Trojan Source) e invisíveis aparecem como `<U+XXXX>`.
  Isso também marca ZWJ, usado em alguns emojis: preferimos expor.
- O arquivo em disco não é alterado por essa exibição.

### 7.8 Gravação atômica
- Temporário de nome aleatório, criação exclusiva, mesma pasta; escrever,
  flush, substituir com `ReplaceFileW` (arquivo novo: `MoveFileEx` sem
  substituir existente; se o destino sumiu na troca, `ReplaceFileW` cai
  para `MoveFileEx`, e se um arquivo novo apareceu no lugar, aborta como
  mudança externa em vez de sobrescrever).
- Erro transitório de sharing/lock/acesso negado (antivírus/indexador
  segurando o arquivo): retry curto com backoff e jitter (5 tentativas,
  ~0,5 s), revalidando o destino antes de cada nova tentativa.
- Caminho longo no Windows: chamadas Win32 usam o prefixo `\\?\`
  (UNC: `\\?\UNC\`) para passar do MAX_PATH; espaços e acentos são
  caminho comum, testados.
- Em falha, manter o original e o buffer, apagar o temporário quando seguro e
  informar. Nunca cair para sobrescrita direta sem confirmação.

### 7.9 Recovery
- A cada 2 s de pausa ou 30 s de digitação, só para buffers sujos.
- `%LOCALAPPDATA%\Orbe\recovery`, restrito ao usuário; gravação atômica.
- Ao iniciar, oferecer comparar, restaurar ou descartar; nunca sobrescrever o
  original automaticamente. Apagar ao salvar ou descartar; expirar em 30 dias.

## 8. Arquivos
- Detectar por BOM: UTF-8, UTF-16 LE/BE e UTF-32 LE/BE (UTF-32 antes
  de UTF-16: o BOM LE de UTF-32 começa com o de UTF-16). Sem BOM:
  UTF-8 válido é UTF-8; o resto é assumido Windows-1252.
- Windows-1252 assumido é somente leitura para gravar: salvar pede
  confirmação explícita (Shift_JIS/GBK/EUC sem BOM caem no assumido e
  gravar na interpretação errada danificaria o arquivo).
- Roundtrip conferido na abertura: se decode->encode não devolve os
  bytes originais, o arquivo fica somente leitura até reabrir com
  outro encoding ou converter explicitamente.
- F1: "Reabrir com encoding: X" (UTF-8/BOM, UTF-16/32 LE/BE,
  Windows-1252, ISO-8859-1, Shift_JIS, GBK, EUC-JP, EUC-KR; legados
  via `golang.org/x/text`, já dependência indireta) relê do disco —
  com edição pendente, pergunta antes de descartar. "Converter
  encoding para: X" troca o encoding de gravação e só grava ao salvar.
- Gravar no encoding original, preservando BOM e fim de linha.
  Caractere sem representação: perguntar antes, nunca substituir em
  silêncio. Salvar sem edição e sem conversão não regrava o arquivo.
- CRLF uniforme vira LF no buffer e volta a CRLF ao salvar.
  Fins de linha mistos são preservados como estão.
- Preservar a presença ou ausência da quebra final.
- Recarga externa, diff, recovery e busca usam o mesmo encoding da
  aba/arquivo (busca tenta legados sem BOM só para leitura).
- Binários (byte NUL, fora de UTF-16/32): recusar.
- Gravação e recuperação: ver 7.8 e 7.9.

## 9. Linguagens
Python, HTML, CSS, JavaScript, TypeScript, R, Rust, Go, Shell/Bash,
PowerShell, Markdown, SQL, PHP. Detecção por extensão e shebang.
Arquivos acima de 2 MB abrem sem highlight (limite a validar).

## 10. Instalação
- Binário em `%LOCALAPPDATA%\Programs\Orbe`, PATH do usuário, sem duplicar.
- `install.ps1` baixa do GitHub Releases com `curl.exe` e confere SHA-256.
- winget: pacote portable com escopo de usuário, após o primeiro release estável.
- Antes de publicar: verificar se o nome "Orbe" está livre (comando e winget).

## 11. Marcos e critérios de aceite
1. **Buffer** (feito): testes passam, inclusive o aleatório.
2. **Arquivos e segurança:** abrir e salvar sem editar gera bytes idênticos;
   testes de falha na gravação, traversal, dispositivos, symlink e junction.
   `safety.Visible` feito.
3. **Editor de uma aba:** digitar, navegar, salvar, recovery após processo morto;
   abrir arquivo com ESC e bidi não altera o terminal.
4. **Abas, seleção, clipboard, busca, mouse.**
5. **Highlight, paleta, fuzzy, trust.** Teclado responde em até 50 ms (p95)
   num arquivo de 1 MB.
6. **Release:** SHA-256, instalação e remoção sem administrador.

## 12. Fora do MVP
LSP, plugins, split, multicursor, Git.

## 13. Limitações conhecidas do buffer
- `String` e validação de posição percorrem as peças: medir com muitas edições.
- Undo é por operação; `Buffer.Group` agrupa uma ação em vários cursores
  num passo só de undo/redo. Agrupar a digitação contínua fica para depois.

## 14. Decisões em aberto
Licença, repositório, formato do arquivo de atalhos.

## 5.4 Explorer, ícones e terminal integrado
- Barra lateral explorer (Ctrl+B): árvore arquivos/diretórios, ícones por
  tipo, setas/Enter/mouse, diretórios primeiro, ignora expansão automática
  de `.git`/`node_modules`. Abrir arquivo da árvore respeita seção 7.
- Ícones: glyphs de texto inspirados no Material Icon Theme, sem embutir
  assets dele; fallback quando fonte não tem Nerd Font.
- Terminal integrado (Ctrl+`): painel inferior, shell do sistema
  (PowerShell no Windows), só comando digitado pelo usuário. Configuração
  de projeto nunca abre terminal nem injeta comando. Saída passa por
  `safety.Visible`. PTY/ConPTY completo fica para etapa seguinte.
- Comandos essenciais VS Code na paleta: salvar tudo, fechar outros,
  duplicar linha, mover linha, selecionar tudo, ir início/fim, zoom fonte
  do terminal é do Windows Terminal, buscar em arquivos (fuzzy nomes).
