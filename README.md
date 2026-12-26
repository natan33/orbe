# Orbe

Editor de texto para terminal, para ajudar no Windows: fácil como o nano
no Linux, com abas, explorer, Dracula e comandos do VS Code. Um único
`orbe.exe`, sem administrador.

![Orbe em uso: explorer, abas, Ctrl+P e paleta F1](docs/orbe.gif)

[Captura em PNG](docs/orbe.png)

    orbe arquivo.py
    orbe a.py b.md:42

Atalhos: Ctrl+P arquivos · F1 paleta · Ctrl+K líder · Ctrl+B explorer ·
Ctrl+S salvar · Ctrl+W fechar aba · Ctrl+F buscar · Ctrl+H substituir ·
Ctrl+G linha · Ctrl+/ comentar · Ctrl+` terminal (PowerShell) · Ctrl+Q sair.
Mouse: clique, arraste, roda, abas.

## Instalar (sem admin)
`install.ps1` baixa do GitHub Releases, confere SHA-256 e instala em
`%LOCALAPPDATA%\Programs\Orbe` + PATH do usuário. Sem release ainda;
por enquanto compile:

    go test ./...
    go build -o dist\orbe.exe .\cmd\orbe

Configuração JSON do usuário; licença MIT. Veja SPEC.md.
