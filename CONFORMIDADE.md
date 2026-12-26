# Orbe — Matriz de conformidade (SPEC seções 5, 7, 8)

Features congeladas nesta revisão. Legenda: **Sim** implementado e testado ·
**Parcial** implementado sem teste automatizado da UI ou incompleto ·
**Não** não implementado. Testes de UI rodam em Linux; nada foi executado
num Windows real ainda.

## Seção 5 — Navegação e atalhos

| Item | Estado | Evidência / lacuna |
|---|---|---|
| Catálogo de comandos/atalhos da tabela | Sim | `command.Definitions`, `TestDefinitionsTabelaDaSpec` |
| Ctrl+P fuzzy arquivos, `>` paleta, F1 | Parcial | UI sem teste automatizado; índice síncrono a cada tecla, teto 5000 |
| Fuzzy subsequência, bônus, sem acento, recentes | Sim | pacote `fuzzy`, testes de score/rank/recentes; UI não passa recentes |
| Indexação 2º plano, cancelável, `.gitignore` | Não | ignora só `.git`/`node_modules`; não segue link de diretório (WalkDir) |
| Paleta mostra atalho, setas/Enter/Esc | Parcial | UI; Esc devolve foco |
| Tecla líder Ctrl+K, rodapé, Esc/2 s | Parcial | T/R/S; timeout checado na tecla seguinte |
| Salvar/nova/fechar/abas Alt+1..9, Ctrl+PgUp/PgDn | Parcial | UI |
| Aba suja ●, fechar pede salvar/descartar/cancelar | Parcial | UI; quit idem |
| Pasta em nomes iguais, aba ativa visível no excesso | Não | título é só o nome; excesso de abas é cortado |
| Cada aba guarda cursor/rolagem/undo | Parcial | por aba; sem teste de troca |
| Mesmo arquivo não abre em duas abas | Sim | identidade resolvida/SameFile, teste symlink+hardlink |
| Undo/redo, copiar/recortar/colar | Parcial | clipboard ver 7.6 |
| Buscar/substituir, ir para linha | Parcial | substituir usa formato `buscar=>novo`, sem campos separados |
| Mover por palavra +Shift, Ctrl+/ comentar | Parcial | comentar só linha atual, prefixos limitados |
| Atalhos remapeáveis, teste nos 3 ambientes | Não | config tem campo, UI não carrega config; sem Windows real |
| Mouse clique/arraste/roda 3 linhas/abas × e meio | Parcial | sem duplo clique palavra nem triplo linha |
| Shift+roda horizontal, 60 quadros/s, margem 3 linhas | Parcial | margem sim; horizontal e teto de quadros não |
| Explorer Ctrl+B, ícones, setas/Enter/mouse (5.4) | Parcial | glyphs texto; sem scroll da árvore além da tela |
| Terminal integrado Ctrl+` (5.4) | Parcial | suspende UI e abre shell; sem painel/ConPTY; só ação do usuário |

## Seção 7 — Segurança

| Item | Estado | Evidência / lacuna |
|---|---|---|
| 7.1 Sem elevação, aviso se elevado | Não | não pede elevação; não detecta/avisa elevado |
| 7.1 Sem rede/telemetria/update | Sim | nenhum código de rede no app |
| 7.1 Sem plugins/hooks/macros | Sim | terminal só por Ctrl+` explícito |
| 7.1 Somente leitura sem alterar ACL | Parcial | fileio recusa sem `AllowReadOnly` (testado); UI não oferece confirmar |
| 7.2 Workspace Trust | Não | config de projeto nunca é lida (restrito por omissão), mas não há confiar/store em `%LOCALAPPDATA%` |
| 7.3 Sensíveis: padrões | Sim | `safety.IsSensitive`, `TestIsSensitive` |
| 7.3 Aviso rodapé, sem recovery | Sim | UI avisa e pula; store recusa sem opt-in (testado) |
| 7.3 Conteúdo fora de logs/erros/índice | Parcial | erros sem conteúdo; fuzzy indexa só nomes (inclui nome sensível) |
| 7.4 Dispositivos/ADS recusados | Sim | `CheckPath`, testes |
| 7.4 CanonicalWithin traversal/symlink escape | Sim | testes incl. link pendurado |
| 7.4 UNC confirmar se não digitado | Não | `IsUNC` existe/testado; UI não confirma origem |
| 7.5 Symlink: salvar no destino, revalidar | Sim | `TestSaveSymlinkWritesTarget`, identidade/mudança testados |
| 7.5 Destino real na aba, confirmar fora do projeto | Não | aba mostra nome do link; sem confirmação |
| 7.5 Hardlink avisar/perguntar | Parcial | fileio recusa sem `AllowHardlinkBreak` (testado); UI não pergunta |
| 7.6 Clipboard explícito, ≤1 MiB | Sim | Windows grava/lê Ctrl+V teto aviso; OSC52 opt-in desligado; recortar só apaga sucesso |
| 7.6 Leitura só Ctrl+V | Sim | GetClipboardData Windows; sem OSC52 "?" |
| 7.6 Paste original, exibição neutralizada | Sim | `TestPasteOriginalWarn`; aviso rodapé |
| 7.7 Escape/bidi/invisível visível | Sim | `safety.Visible` em conteúdo/nomes/erros/paleta; teste com OSC 52 |
| 7.8 Gravação atômica ReplaceFileW/MoveFileEx | Parcial | implementado; testes de falha em Linux, sem Windows real |
| 7.8 Falha mantém original, apaga temp, sem fallback direto | Sim | `TestAtomicWriteFailureKeepsOriginal` |
| 7.9 Recovery atômico, sensível fora, expira 30 d | Sim | store testada (write/list/load/delete/prune/traversal) |
| 7.9 Ritmo 2 s, comparar/restaurar/descartar | Parcial | UI ao iniciar C/R/D, reusa ID; sem teste UI Windows |
| 7.9 Apagar ao salvar/descartar | Parcial | apaga ao salvar; descartar aba não apaga |

## Seção 8 — Arquivos

| Item | Estado | Evidência / lacuna |
|---|---|---|
| UTF-8, BOM, UTF-16 LE/BE, Windows-1252 | Sim | round-trip testado |
| Sem BOM/UTF-8 inválido assume 1252 e avisa | Sim | aviso rodapé |
| Encoding original, sem representação pergunta | Parcial | UI confirma UTF-8; mudança externa sobrescrever/recarregar; readonly/hardlink confirma |
| CRLF uniforme ↔ LF, mistos preservados | Sim | testes de line endings |
| Quebra final preservada | Sim | round-trip |
| Binário NUL recusado | Sim | testes |
| Abrir+salvar sem editar = bytes idênticos | Sim | `TestLoadSaveIdenticalBytes` |
| Highlight desligado >2 MB, cache | Sim | `syntax.Cache`, aviso no rodapé, testes de limite/cache |

## Lacunas prioritárias para revisão
1. Workspace Trust (7.2) e confirmações da UI (UNC, hardlink, somente
   leitura, symlink fora do projeto) — fileio já recusa, falta perguntar.
2. Recovery: restaurar/comparar/descartar ao iniciar.
3. Abas: deduplicar arquivo, nomes iguais com pasta, excesso rolável.
4. Fuzzy: indexação em segundo plano + `.gitignore` + recentes na UI.
5. Validar tudo num Windows real (clipboard API/OSC 52, ReplaceFileW,
   atalhos interceptados pelo Windows Terminal).
