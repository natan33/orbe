# Benchmarks do Orbe

Números medidos em **2026-12-27, Linux** (VM: 4 vCPU AMD EPYC 9D25,
8 GB RAM, Go 1.25.5). Não são números de Windows nem de máquina
fraca de 4 GB — servem de linha de base para comparar mudanças.
Perfis de recurso (Ultra Light etc.) **ainda não existem**: primeiro
medir, depois decidir onde vale cortar.

Reproduzir:

```sh
go test -run '^$' -bench . -benchmem ./internal/ui/ ./internal/search/ ./internal/fuzzy/ ./internal/syntax/
```

## Startup e memória (binário Linux)

| Medida | Valor |
|---|---|
| `orbe --version` (processo inteiro) | ~21 ms, RSS máx. ~11 MB |
| `orbe doctor` | ~20 ms, RSS máx. ~11 MB |
| Tamanho `orbe` Linux amd64 | 8,9 MB |
| Tamanho `orbe.exe` Windows amd64 | 9,0 MB |
| Tamanho `orbe-admin` Linux amd64 | 2,6 MB |

RSS da TUI aberta/editando ainda não foi medido de forma confiável.

## Arquivo grande e edição

| Benchmark | Tempo | Alocado/op |
|---|---|---|
| Abrir aba 1 MB (`OpenTab`) | 6,8 ms | 6,3 MB |
| Abrir aba 10 MB | 43,6 ms | 62,8 MB |
| Inserir+apagar 1 caractere em arquivo de 1 MB | 0,25 ms | 1,06 MB |
| Diff de 5 mil linhas (3 mudanças) | 0,20 ms | 0,16 MB |

Leitura honesta: abrir aloca ~6× o tamanho do arquivo (cópias de
texto/encoding/buffer) e cada tecla num arquivo de 1 MB aloca ~1 MB
(cópias de string na UI). Funciona, mas é o primeiro lugar para
otimizar se o alvo for máquina fraca com arquivo grande.

## Busca e navegação

| Benchmark | Tempo | Alocado/op |
|---|---|---|
| Listar 200 arquivos (`.gitignore` incluso) | 0,20 ms | 45 KB |
| Buscar texto em 200 arquivos (teto 100 resultados) | 0,23 ms | 70 KB |
| Fuzzy rank em 10 mil caminhos (Ctrl+P) | 14,5 ms | 2,6 MB |

A busca para no teto de resultados, então o número é otimista para
termo raro em projeto grande. O Ctrl+P com 10 mil caminhos a
~15 ms/tecla é aceitável, mas não é grátis.

## Highlight (o gargalo conhecido)

| Benchmark | Tempo |
|---|---|
| Highlight Python 10 KB | 41 ms |
| Highlight Python 100 KB | 439 ms |
| Highlight Python 1 MB | 4,3 s |

O Chroma é lento e não incremental. Mitigações já no editor:
cache por hash do texto+linguagem e highlight desligado acima de
2 MB. Mesmo assim, arquivo de ~100 KB pode travar a primeira
pintura. Otimizar isto (só região visível) vale mais que qualquer
perfil de recurso neste momento.
