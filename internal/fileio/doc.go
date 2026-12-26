// Package fileio carrega e grava arquivos preservando encoding e fim de
// linha, com gravação atômica e cópias de recuperação. Contrato em SPEC.md,
// seções 7.3–7.9 e 8. Toda gravação em arquivo do usuário passa por aqui.
package fileio
