# Smoke test manual no Windows

Checklist para validar o Orbe num Windows real (10 ou 11), antes de
release. A CI (`windows-latest`) prova vet/testes/build; este roteiro
prova a experiência que a CI não vê: terminal, clipboard entre
programas, instalação e recuperação. Marque cada item e anote versão
do Windows, terminal e resultado no fim.

Preparação: use uma pasta descartável (ex.: `C:\Temp\orbe-smoke`) com
cópias, nunca arquivo importante. Tenha `orbe.exe` e `orbe-admin.exe`
da mesma build.

Automatizado (também roda na CI Windows x64 e ARM64): `smoke.ps1` na
raiz do repositório cria fixtures descartáveis — UTF-8, UTF-8 BOM,
UTF-16 LE/BE, UTF-32 LE, Windows-1252, Shift_JIS e `COMMIT_EDITMSG`,
em pasta/arquivo com espaços e acentos — roda `--version`, `--help`,
`doctor` e `orbe-admin status` e confere que nenhum byte muda:

```powershell
.\smoke.ps1 -Orbe .\dist\orbe.exe -Admin .\dist\orbe-admin.exe
.\smoke.ps1 -Interactive   # abre cada fixture com --wait; Ctrl+Q fecha
```

## 1. Básico nos três terminais

Repita em Windows Terminal, PowerShell 5.1/7 e CMD:

- [ ] `.\orbe.exe --version` e `.\orbe.exe --help` respondem.
- [ ] `.\orbe.exe teste.py` abre com explorer, abas e rodapé legíveis.
- [ ] Sem arquivo: primeira tela mostra atalhos; F1 tem "Ajuda: atalhos" primeiro.
- [ ] `GIT_EDITOR="orbe --wait"`: commit abre, Ctrl+S salva, Ctrl+Q retorna e o git usa a mensagem.
- [ ] Digitar, Enter (autoindent), Ctrl+S salva, Ctrl+Q sai.
- [ ] Ctrl+P acha arquivo; F1 abre a paleta; Ctrl+B esconde o explorer.
- [ ] Mouse: clique posiciona, arraste seleciona, roda rola, clique na
      aba troca, `×` fecha.
- [ ] Redimensionar a janela não quebra o desenho.
- [ ] Fonte sem Nerd Font: ícones viram glyphs simples, sem caixinhas
      que impeçam o uso.

## 2. Clipboard entre programas

- [ ] Copiar no Orbe (Ctrl+C) e colar no Bloco de Notas.
- [ ] Copiar no Bloco de Notas e colar no Orbe (Ctrl+V), com acentos.
- [ ] Recortar (Ctrl+X) só apaga depois de copiar com sucesso.
- [ ] Colar texto com escape/bidi: exibição neutralizada, conteúdo
      original preservado ao salvar.

## 3. Arquivos e encodings

- [ ] Abrir e salvar sem editar: bytes e horário inalterados.
- [ ] UTF-8, UTF-8 com BOM, UTF-16 LE/BE, Windows-1252 e CRLF/LF:
      editar uma linha e conferir que o resto não muda.
- [ ] Arquivo somente leitura pede confirmação antes de gravar.
- [ ] Caminho com espaços e acentos abre e salva.
- [ ] Symlink/junction: rodapé mostra `link → destino`; salvar grava
      no destino; destino fora da pasta pede confirmação ao abrir.
- [ ] Hardlink pede confirmação antes de separar.
- [ ] `.env` (sensível): aviso no rodapé, fora do Ctrl+P e da busca,
      sem cópia de recuperação.

## 4. Mudança externa e recuperação

- [ ] Com o arquivo aberto e sem edição local, mudar por fora
      (Bloco de Notas/agente): Orbe recarrega e avisa; F1 mostra o
      diff e "Voltar à versão anterior" restaura sem gravar.
- [ ] Com edição local pendente, mudar por fora: Orbe mantém o texto
      e pergunta ao salvar (sobrescrever/recarregar).
- [ ] Editar sem salvar, esperar a cópia de recuperação, matar o
      processo (Gerenciador de Tarefas) e reabrir: comparar /
      restaurar / descartar funcionam; restaurar não sobrescreve o
      original.
- [ ] Fechar aba suja escolhendo descartar apaga a cópia de
      recuperação (não reaparece ao reabrir).

## 5. Processo elevado

- [ ] Abrir o terminal como administrador e rodar o Orbe: rodapé
      avisa "processo elevado (admin)".
- [ ] Sem elevação, nenhum aviso e nenhum pedido de UAC.

## 6. Doctor e admin (somente leitura)

- [ ] `.\orbe.exe doctor` lista Python/Node/Go/Git do PATH sem
      executar nada e avisa PATH problemático.
- [ ] `.\orbe-admin.exe status` mostra CPU/RAM/disco/uptime batendo
      com o Gerenciador de Tarefas; `--processes` lista processos sem
      argumentos de linha de comando.

## 7. Instalação sem admin

- [ ] `install.ps1` (ou `-Version vX.Y.Z-rc.N`) instala em
      `%LOCALAPPDATA%\Programs\Orbe`, confere SHA-256 e adiciona ao
      PATH do usuário, sem pedir administrador.
- [ ] Terminal novo: `orbe arquivo.py` funciona.
- [ ] Remover a pasta e a entrada do PATH desfaz a instalação.
- [ ] SmartScreen: anotar o aviso (executável sem assinatura).

## Resultado

- Data:
- Windows (versão/build):
- Terminais testados:
- Build do Orbe (`--version` / commit):
- Falhas encontradas (link da issue):
