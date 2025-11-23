package main

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

func somarIguais(valores []string) []string {
	if len(valores) == 0 {
		return []string{}
	}

	mapValores := make(map[string]int, len(valores))
	for _, item := range valores {
		chave, valorStr, encontrado := strings.Cut(item, ":")

		if encontrado {
			valor, err := strconv.Atoi(valorStr)
			if err == nil {
				mapValores[chave] += valor
			}
		}
	}

	chaves := make([]string, 0, len(mapValores))
	for chave := range mapValores {
		chaves = append(chaves, chave)
	}

	sort.Strings(chaves)

	resultado := make([]string, 0, len(mapValores))

	for _, chave := range chaves {
		resultado = append(resultado, fmt.Sprintf("%s:%s", chave, strconv.Itoa(mapValores[chave])))
	}

	return resultado
}

func main() {
	valores := []string{"D:7", "A:1", "B:0", "A:11", "C:-3", "B:1", "C:3"}

	result := somarIguais(valores)

	fmt.Println(result)
}
