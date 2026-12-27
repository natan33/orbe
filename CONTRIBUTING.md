# Contribuindo com o Orbe

O Orbe é um editor de terminal leve para Windows (Go, executável
único, sem runtime e sem administrador). Contribuição boa aqui é
pequena, testada e sem comprometer a segurança do arquivo do usuário.

## Antes de codar

- Leia `SPEC.md` (regras de segurança na seção 7), `AGENTS.md` e
  `CONFORMIDADE.md` (o que já existe e o que falta).
- Uma branch por tarefa. Issue primeiro para mudança de comportamento.
- Nova dependência precisa de justificativa na issue/PR.
- Não mude a API de `internal/buffer` sem atualizar `SPEC.md`.

## Regras que não se negociam

- Nenhum texto externo vai ao terminal sem `safety.Visible`.
- Sem rede, telemetria, plugins, macros ou execução automática de
  comando do projeto. Terminal só por ação explícita do usuário.
- Gravação em arquivo do usuário só por `internal/fileio`, de forma
  atômica e preservando encoding/BOM/fim de linha.
- Arquivo sensível (`.env`, chaves): aviso, sem recovery, fora de
  busca/índice/logs.
- `cmd/orbe` não importa `internal/admin` (a CI confere).
- Todo código de caminho ou gravação precisa de teste de falha.

## Rodando os testes

Precisa de Go (versão do `go.mod`):

```sh
gofmt -l .
go vet ./...
GOOS=windows go vet ./...
go test ./...
```

Cobertura dos pacotes críticos (medida em 27/12/2026, Linux):
`internal/fileio` 85,9%, `internal/clipboard` 81,8%,
`internal/safety` 86,0% (`go test -cover ./internal/fileio/
./internal/clipboard/ ./internal/safety/`).

## Pull request

- Commits pequenos e descritivos; um assunto por PR.
- Descreva o que mudou, como testou e o que ficou de fora.
- Mudança visível no Windows: rode o checklist de
  `docs/SMOKE_WINDOWS.md` no que for afetado e conte o resultado.
- Atualize `README.md`/`docs/MANUAL.md`/`CONFORMIDADE.md` quando o
  comportamento mudar — documento desatualizado é bug.
