package main

import (
	"bufio"
	"fmt"
	"math/rand"
	"os"
	"strings"
	"time"
)

const (
	Pedra   = "pedra"
	Papel   = "papel"
	Tesoura = "tesoura"
	Sair    = "sair"
)

var opcoes = []string{Pedra, Papel, Tesoura}

var regras = map[string]string{
	Pedra:   Tesoura,
	Papel:   Pedra,
	Tesoura: Papel,
}

func main() {
	rand.Seed(time.Now().UnixNano())

	reader := bufio.NewReader(os.Stdin)

	var vitoriasUsuario int
	var vitoriasComputador int
	var empates int

	fmt.Println("===================================")
	fmt.Println("      Bem-vindo ao Joquempô")
	fmt.Println("===================================")
	fmt.Println("Opções disponíveis:")
	fmt.Println("- pedra")
	fmt.Println("- papel")
	fmt.Println("- tesoura")
	fmt.Println("- sair")
	fmt.Println()

	for {
		fmt.Print("Digite sua jogada: ")
		entrada, _ := reader.ReadString('\n')
		entrada = strings.TrimSpace(strings.ToLower(entrada))

		if entrada == Sair {
			fmt.Println("\nEncerrando o jogo...")
			break
		}

		if !jogadaValida(entrada) {
			fmt.Println("Jogada inválida! Tente novamente.\n")
			continue
		}

		jogadaComputador := escolherJogadaComputador()

		fmt.Printf("Você jogou: %s\n", entrada)
		fmt.Printf("Computador jogou: %s\n", jogadaComputador)

		resultado := determinarVencedor(entrada, jogadaComputador)

		switch resultado {
		case "usuario":
			fmt.Println("Você venceu esta rodada!")
			vitoriasUsuario++
		case "computador":
			fmt.Println("O computador venceu esta rodada!")
			vitoriasComputador++
		default:
			fmt.Println("Empate!")
			empates++
		}

		fmt.Println("\nPlacar atual:")
		fmt.Printf("Usuário: %d | Computador: %d | Empates: %d\n", vitoriasUsuario, vitoriasComputador, empates)
		fmt.Println("-----------------------------------")
	}

	fmt.Println("\nPlacar final:")
	fmt.Printf("Usuário: %d | Computador: %d | Empates: %d\n", vitoriasUsuario, vitoriasComputador, empates)
	fmt.Println("Obrigado por jogar!")
}

func jogadaValida(jogada string) bool {
	return jogada == Pedra || jogada == Papel || jogada == Tesoura
}

func escolherJogadaComputador() string {
	indice := rand.Intn(len(opcoes))
	return opcoes[indice]
}

func determinarVencedor(jogadaUsuario, jogadaComputador string) string {
	if jogadaUsuario == jogadaComputador {
		return "empate"
	}

	if regras[jogadaUsuario] == jogadaComputador {
		return "usuario"
	}

	return "computador"
}
