package main

import (
	"fmt"
	"math"
	"runtime"
	"time"
)

func forifelseswitch() {
	defer fmt.Println("world") // adia a execução até o final da função
	// argumentos avaliados imediatamente
	// Chamadas de funções adiadas são empurradas por uma pilha.
	fmt.Println("hello")

	defer fmt.Println(0)
	defer fmt.Println(1)

	sum := 0
	for i := 0; i < 10; i++ {
		sum += i
	}
	fmt.Println(sum)

	sum = 0
	for sum < 10 { // instrução inicial e a pós-instrução são opcionais
		// For é o "while" de Go
		sum++
	}
	fmt.Println(sum)

	fmt.Println(sqrt(2), sqrt(-4))

	fmt.Println(
		pow(3, 2, 10),
		pow(3, 3, 20),
	)

	fmt.Print("Go runs on ")
	switch os := runtime.GOOS; os {
	//  Go apenas executa o caso selecionado,
	// não todos os casos que seguem. De fato,
	// a declaração break que é necessária no final de cada caso naquelas linguagens
	// é fornecido automaticamente no Go.
	// valiam casos de cima para baixo, parando quando um caso for bem-sucedido
	case "darwin":
		fmt.Println("OS X.")
	case "linux":
		fmt.Println("Linux.")
	default:
		fmt.Printf("%s.\n", os)
	}

	t := time.Now()
	switch { //  o mesmo que switch true
	case t.Hour() < 12:
		fmt.Println("Good morning!")
	case t.Hour() < 17:
		fmt.Println("Good afternoon.")
	default:
		fmt.Println("Good evening.")
	}
}

func sqrt(x float64) string {
	if x < 0 { // chaves obrigatórias, () opcionais
		return sqrt(-x) + "i"
	}
	return fmt.Sprint(math.Sqrt(x))
}

func pow(x, n, lim float64) float64 {
	if v := math.Pow(x, n); v < lim {
		return v
	} else {
		fmt.Printf("%g >= %g\n", v, lim)
	}
	return lim
}
