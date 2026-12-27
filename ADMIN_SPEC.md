# Orbe Admin — especificação (etapa 1, somente leitura)

Binário **separado** do editor: `cmd/orbe-admin`. O editor (`cmd/orbe`)
não importa `internal/admin` — a CI verifica essa separação. Quem só quer
editar texto não carrega código de administração, e quem administra não
precisa abrir o editor.

## Etapa 1 (esta)

`orbe-admin status [--processes]` e `orbe-admin processes`, saída em texto:

- CPU (amostra curta), RAM total/usada, disco do sistema, uptime,
  load average (Linux) e hostname/SO/arquitetura.
- Lista de processos somente leitura: PID, PPID, estado, usuário (Linux)
  e nome do executável. **Sem** linha de comando e **sem** variáveis de
  ambiente — argumentos podem conter segredos.
- Linux lê `/proc` e `statfs`; Windows usa APIs do sistema
  (memória, tempos de CPU, disco, snapshot de processos).
- Sem rede, sem shell e sem executar programas externos: nada de
  `exec.Command`, então não há injeção de comando nem dependência de
  ferramentas instaladas. Se um dia algum coletor precisar executar algo,
  será binário fixo, argumentos fixos, timeout curto e teto de saída.
- Campo sem permissão ou indisponível vira nota `indisponível: ...` na
  saída; o comando não falha inteiro por um campo.
- Todo texto vindo do sistema (hostname, nome de processo, notas) passa
  por `safety.Visible` antes de ir ao terminal: escape/bidi/invisível não
  injeta sequência no terminal de quem lê.

## Ameaças consideradas

- **Injeção de terminal** por nome de processo/hostname hostil → Visible.
- **Vazamento de segredo** por argumentos/env de processo → não coletar.
- **Elevação silenciosa** → nunca pedir nem usar privilégio além do
  usuário atual; sem permissão = indisponível, não tentativa de escalar.
- **Ação destrutiva disfarçada de leitura** → etapa 1 não escreve nada:
  sem kill, sem start/stop de serviço/container, sem SSH, sem rede.
- **Travar o terminal** → leituras locais rápidas, amostra de CPU curta
  e lista de processos com teto de linhas exibidas.

## Fora de escopo (etapas futuras, decisão explícita uma a uma)

Dashboard TUI ao vivo, log explorer (journalctl/Docker), Docker/serviços
com start/stop, kill de processo, rede (portas/DNS/TLS), SSH manager e
qualquer operação de escrita. Cada um entra read-only primeiro, com
confirmação antes de qualquer ação destrutiva e sem armazenar senha.
