package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type MoedaRecebida struct {
	Base   string             `json:"base"`
	Date   string             `json:"date"`
	Moedas map[string]float64 `json:"rates"`
}

func main() {

	if len(os.Args) != 3 {
		os.Exit(1)
	}

	valorStr := os.Args[1]
	moedaDestino := strings.ToUpper(os.Args[2])

	valorBRL, erro := strconv.ParseFloat(valorStr, 64)
	if erro != nil {
		fmt.Fprintf(os.Stderr, "O valor informado é inválido")
		return
	}

	if valorBRL < 0 {
		fmt.Fprintf(os.Stderr, "Valor informado menor que 0")
		return
	}

	arquivo, erro := os.Open("moedas.json")
	if erro != nil {
		errors.New("Ocorreu um erro ao abrir o arquivo JSON")
		return
	}
	defer arquivo.Close()

	var moedas MoedaRecebida
	if erro := json.NewDecoder(arquivo).Decode(&moedas); erro != nil {
		errors.New("Ocorreu um erro ao converter o json")
		return
	}

	moeda, existe := moedas.Moedas[moedaDestino]
	if !existe {
		fmt.Println("A moeda informada não está mapeada")
		return
	}

	result := moeda * valorBRL
	fmt.Printf("%.2f", result)
}
