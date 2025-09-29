package main

import (
	"fmt"  // import "fmt",
	"math" // import "math"
	"math/cmplx"
	"math/rand"
	"time"
)

var ( //  declarações de variáveis podem ser "construídas" em blocos
	ToBe   bool       = false
	MaxInt uint64     = 1<<64 - 1
	z      complex128 = cmplx.Sqrt(-5 + 12i)
)

/*
bool

string

int  int8  int16  int32  int64
uint uint8 uint16 uint32 uint64 uintptr

byte // pseudônimo para uint8

rune // pseudônimo para int32
     // representa um ponto de código Unicode

float32 float64

complex64 complex128
*/

// declara uma lista de variáveis, como em listas de argumentos de função, o tipo é o último passado
// pode estar num pacote ou a nível de função
// var i, j int = 1, 2 // pode incluir inicializadores, uma por variáve
// inicializador presente, tipo pode ser omitido

const Pi = 3.14 // declaração de constante
// := nao pode ser usado
// seq. de caracteres. booleanos ou valores numéricos
// constante sem tipo pega o tipo necessário pelo seu contexto

func index() {

	var x int = 42             // i := 42
	var f float64 = float64(x) // f := float64(x)
	var u uint = uint(f)       // u := uint(f)
	fmt.Println(u)             // atribuição entre os itens de tipo diferente requer uma conversão explícita.

	z := 3.142 // constante numérica não tipificada, a nova variável pode ser um int, float64, ou complex128 dependendo da precisão da constante

	var zero int
	var false bool
	var empty string
	fmt.Printf("%d\n", zero)
	fmt.Printf("%t\n", false)
	fmt.Printf("%q\n", empty)
	fmt.Printf("Type: %T Value: %v\n", ToBe, ToBe)
	fmt.Printf("Type: %T Value: %v\n", MaxInt, MaxInt)
	fmt.Printf("Type: %T Value: %v\n", z, z)
	var i int
	var c, python, java = true, false, "no!" // o tipo pode ser omitido se houver um inicializador
	rust := "sim!"                           // atribuição curta, var c/ tipo implícito, só pode ser usada dentro de funções
	fmt.Println("My favorite number is", rand.Intn(10))
	fmt.Println(math.Pi) // Em Go, um nome é exportado se ele começa com uma letra maiúscula
	fmt.Println(add(42, 13))
	a, b := swap("hello", "world")
	fmt.Println(a, b)
	fmt.Println(i, c, python, java, rust)
	fmt.Println("A hora agora é", time.Now())

}

func add(x, y int) int { // x int, y int
	return x + y
}

func swap(x, y string) (string, string) {
	return y, x // Uma função pode retornar qualquer número de resultados.
}

func split(sum int) (x, y int) { // Valores de retorno de Go podem ser nomeados e agirem apenas como variáveis.
	x = sum * 4 / 9
	y = sum - x
	return // A declaração return sem argumentos retorna os valores atuais dos resultados. Isto é conhecido como um retorno "limpo".
	// devem ser usadas apenas em funções curtas
}
