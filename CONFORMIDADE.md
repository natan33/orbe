# Orbe — Matriz de conformidade (SPEC seções 5, 7, 8)

Features congeladas nesta revisão. Legenda: **Sim** implementado e testado ·
**Parcial** implementado sem teste automatizado da UI ou incompleto ·
**Não** não implementado. Duas evidências distintas, sem confundir:
**CI Windows** (`windows-latest` + `windows-11-arm`: vet, testes,
build e `smoke.ps1` com fixtures de encoding/espaços/acentos a
cada push — prova o código Windows, não a experiência) e **manual**
(Browserling Windows 10, 27/12/2026: abrir/editar/salvar `teste.py`,
`doctor` e `orbe-admin status`; sessão curta, sem clipboard entre
programas, junctions, instalação nem atalhos dos 3 terminais).

## Seção 5 — Navegação e atalhos

| Item | Estado | Evidência / lacuna |
|---|---|---|
| Catálogo de comandos/atalhos da tabela | Sim | `command.Definitions`, `TestDefinitionsTabelaDaSpec` |
| Ctrl+P fuzzy arquivos, `>` paleta, F1 | Parcial | índice síncrono a cada tecla, teto 5000; ajuda é o 1º item da paleta e a aba vazia mostra atalhos, com teste |
| `--wait`/`-w` GIT_EDITOR, `+linha`, flag desconhecida | Sim | parse e fechar última aba/salvar-e-sair testados; retorno ao git real é manual |
| Fuzzy subsequência, bônus, sem acento, recentes | Sim | pacote `fuzzy` + recentes no Ctrl+P (config do usuário, sem sensíveis), testes |
| Indexação 2º plano, cancelável, `.gitignore` | Parcial | `.gitignore` simples (negacão, `**`, aninhado) no Ctrl+P/busca, testes; índice síncrono, teto 5000 |
| Paleta mostra atalho, setas/Enter/Esc | Parcial | UI; Esc devolve foco |
| Tecla líder Ctrl+K, rodapé, Esc/2 s | Parcial | T/R/S; timeout checado na tecla seguinte |
| Salvar/nova/fechar/abas Alt+1..9, Ctrl+PgUp/PgDn | Parcial | UI |
| Aba suja ●, fechar pede salvar/descartar/cancelar | Parcial | UI; quit idem |
| Pasta em nomes iguais, aba ativa visível no excesso | Não | título é só o nome; excesso de abas é cortado |
| Cada aba guarda cursor/rolagem/undo | Parcial | por aba; sem teste de troca |
| Mesmo arquivo não abre em duas abas | Sim | identidade resolvida/SameFile, teste symlink+hardlink |
| Undo/redo, copiar/recortar/colar | Parcial | clipboard ver 7.6 |
| Buscar/substituir, ir para linha | Parcial | substituir `buscar=>novo`; busca nos arquivos Ctrl+Shift+F respeita `.gitignore`, pula sensível/binário, teste |
| Mover por palavra +Shift, Ctrl+/ comentar | Parcial | comentar só linha atual, prefixos limitados |
| Atalhos remapeáveis, teste nos 3 ambientes | Parcial | `keybindings` na config do usuário, conflito ignorado, teste; sem Windows real |
| Mouse clique/arraste/roda 3 linhas/abas × e meio | Parcial | sem duplo clique palavra nem triplo linha |
| Shift+roda horizontal, 60 quadros/s, margem 3 linhas | Parcial | margem sim; horizontal e teto de quadros não |
| Explorer Ctrl+B, ícones, setas/Enter/mouse (5.4) | Parcial | glyphs texto; sem scroll da árvore além da tela |
| Terminal integrado Ctrl+` (5.4) | Parcial | suspende UI e abre shell; sem painel/ConPTY; só ação do usuário |

## Seção 7 — Segurança

| Item | Estado | Evidência / lacuna |
|---|---|---|
| 7.1 Sem elevação, aviso se elevado | Parcial | não pede elevação; Windows lê o token (UAC) e o rodapé avisa "processo elevado", teste do aviso; falta confirmar elevado num Windows real |
| 7.1 Sem rede/telemetria/update | Sim | nenhum código de rede no app |
| 7.1 Sem plugins/hooks/macros | Sim | terminal só por Ctrl+` explícito |
| 7.1 Somente leitura sem alterar ACL | Sim | fileio recusa sem `AllowReadOnly`; UI confirma antes |
| 7.2 Workspace Trust | Parcial | restrito por omissão, config de projeto nunca lida; "Confiar nesta pasta" grava `trustedFolders` na config do usuário, teste |
| 7.3 Sensíveis: padrões | Sim | `safety.IsSensitive`, `TestIsSensitive` |
| 7.3 Aviso rodapé, sem recovery | Sim | UI avisa e pula; store recusa sem opt-in (testado) |
| 7.3 Conteúdo fora de logs/erros/índice | Sim | erros sem conteúdo; `ListFiles` filtra sensíveis do índice fuzzy/busca, teste |
| 7.4 Dispositivos/ADS recusados | Sim | `CheckPath`, testes |
| 7.4 CanonicalWithin traversal/symlink escape | Sim | testes incl. link pendurado |
| 7.4 UNC confirmar se não digitado | Sim | abrir via explorer/Ctrl+P/busca confirma UNC e destino fora da raiz |
| 7.5 Symlink: salvar no destino, revalidar | Sim | identidade/tamanho/data e pasta-pai resolvida revalidados imediatamente antes da troca; junction/symlink da pasta-pai redirecionado aborta (`TestRevalidateParentJunctionRetarget`, pode pular sem privilégio no Windows) |
| 7.5 Destino real na aba, confirmar fora do projeto | Sim | confirma abrir fora da raiz; rodapé mostra `link → destino`, teste |
| 7.5 Hardlink avisar/perguntar | Sim | fileio recusa; UI confirma antes de separar |
| 7.6 Clipboard explícito, ≤1 MiB | Sim | Windows grava/lê Ctrl+V teto aviso; OSC52 opt-in desligado; recortar só apaga sucesso |
| 7.6 Leitura só Ctrl+V | Sim | GetClipboardData Windows; sem OSC52 "?" |
| 7.6 Paste original, exibição neutralizada | Sim | `TestPasteOriginalWarn`; aviso rodapé |
| 7.7 Escape/bidi/invisível visível | Sim | `safety.Visible` em conteúdo/nomes/erros/paleta; teste com OSC 52 |
| 7.8 Gravação atômica ReplaceFileW/MoveFileEx | Parcial | CI Windows roda os testes; manual só salvar comum no Browserling; falha parcial 1176/1177 preserva temporário e mostra caminho (injeção `TestReplacePartialPreservesTemp`), sem falha real provocada |
| 7.8 Falha mantém original, apaga temp, sem fallback direto | Sim | exceção: 1176/1177 preserva o temporário (pode ser a única cópia do conteúdo novo) e o erro mostra o caminho |
| 7.9 Recovery atômico, sensível fora, expira 30 d | Sim | store testada (write/list/load/delete/prune/traversal) |
| 7.9 Ritmo 2 s, comparar/restaurar/descartar | Parcial | UI ao iniciar C/R/D, reusa ID; sem teste UI Windows |
| 7.9 Apagar ao salvar/descartar | Sim | apaga ao salvar e ao descartar aba suja/sair descartando, teste |

## Seção 8 — Arquivos

| Item | Estado | Evidência / lacuna |
|---|---|---|
| UTF-8, BOM, UTF-16/32 LE/BE, Windows-1252 | Sim | round-trip testado, UTF-32 antes de UTF-16 |
| Sem BOM/UTF-8 inválido assume 1252 e avisa | Sim | aviso rodapé; somente leitura até confirmar |
| Roundtrip mismatch = somente leitura | Sim | `TestRoundTripMismatchReadOnly`, fuzz Decode |
| Reabrir/converter encoding (ISO-8859-1, Shift_JIS, GBK, EUC-JP/KR) | Sim | F1, pergunta com edição pendente; x/text |
| Encoding original, sem representação pergunta | Parcial | UI confirma UTF-8; mudança externa sobrescrever/recarregar; readonly/hardlink confirma |
| Salvar sem editar não regrava | Sim | `TestSaveWithoutEditDoesNotRewrite` (mtime intacto) |
| CRLF uniforme ↔ LF, mistos preservados | Sim | testes de line endings |
| Quebra final preservada | Sim | round-trip |
| Binário NUL recusado | Sim | testes |
| Abrir+salvar sem editar = bytes idênticos | Sim | `TestLoadSaveIdenticalBytes` |
| Highlight desligado >2 MB, cache | Sim | `syntax.Cache`, aviso no rodapé, testes de limite/cache |

## Lacunas prioritárias para revisão
1. Validar manualmente num Windows real o que a CI não prova:
   clipboard API/OSC 52 entre programas, junctions, atalhos
   interceptados pelo Windows Terminal/CMD/PowerShell, instalação sem
   admin, recovery matando o processo. CI (`windows-latest`) já roda
   vet/testes/build; Browserling cobriu só o smoke manual acima.
2. Release: workflow por tag `v*` gera exe amd64/arm64 + SHA-256;
   tag `rc` sai como prerelease e `install.ps1 -Version` instala a
   versão indicada; não publicar sem confirmar workflow e teste
   Windows real.
3. Abas: nomes iguais com pasta, excesso rolável, duplo/triplo clique.
4. Fuzzy: indexação em segundo plano (recentes na UI já feitos).
5. Multicursor básico (Ctrl+D com volta ao início, undo agrupado) e
   autoindent básico no Enter feitos com teste; busca nos arquivos
   sem regex (regex com prévia é o próximo passo, ver ROADMAP.md);
   split/Git/PTY/LSP/Vim/plugins/IA/MCP/macros adiados.

Cobertura medida em 27/12/2026 (Linux, `go test -cover`):
`internal/fileio` 85,9%, `internal/clipboard` 81,8%,
`internal/safety` 86,0%. Checklist manual em
[docs/SMOKE_WINDOWS.md](docs/SMOKE_WINDOWS.md).
