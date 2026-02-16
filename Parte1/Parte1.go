package Parte1

import (
	"GO/mathutil"
	"errors"
	"fmt"
	"time"
)

const Pi = 3.14
const (
	A = 1
	B = 2
)

// ----------persoona----------------
type Persona struct {
	Nombre string
	Edad   int
}

// ------------expricacion de struct
type Rectangulo struct {
	Width, height float64
}

// ---------------explicacion de interfface
type Hablador interface {
	Hablar() string
}

type Perro struct{}

// "math"
func Main() {

	// fmt.Println("hola mundo")
	// fmt.Println(mathutil.Sum(1, 1))
	// fmt.Println(math.Sqrt(144))

	// variables()
	// condicionoes2()
	// Condiciones3()
	//-----Ciclos-------//
	// For()
	// Rage()
	//-----------Condicion de switch------------------
	// Switch()
	//Switch2()

	//----------------------notas -------------------------//
	/*
		"breack" sales del ciclo
		 "continue" sale soolamente una inetracion

		//range para ver colexiones (json)
		//defer retrasa ejecucion
	*/

	// usoStruct1()
	// rec := Rectangulo{Width: 5, height: 5}
	// fmt.Println(rec.area() /**/)
	//---------Uso de go (tareas asincronas )-------------//

	//--- invbestigacion
	// investigar mas sobre chan
	//

	// Usodego()

	// UsoDeChanal()
	// UsoDeChanal2()

	// UsoDeSelect()
	// UsosdeMap()

	// UsoDeInterface1()
	// UsoDeInterface2() //interface puede considerarse com un ANY (recomendablemente no utilizarlo demaciadas veces)
	UsodeGointo()
}

func add(x, y int) int {
	return x + y
}

func dividir(x, y int) (int, error) {
	if y <= 0 {
		return 0, errors.New("no puede ser cero")
	}
	return x / y, nil
}
func variables() {
	var x int = 5
	fmt.Println(x)
	var a, b = 3, 3
	fmt.Print(a, b)
	z := 5 //solo con funciones
	fmt.Println(z)
	fmt.Println(mathutil.Eded)
}
func condicionoes2() {
	fmt.Println(Pi)
	fmt.Print(A + B)
	divicion, err := dividir(1, 2)
	if err != nil {
		fmt.Println("hubo un errior!!")
	}
	fmt.Println(divicion)

	if y := 10; y > 5 {
		fmt.Print("y es mayor de 5")
	}

}
func Condiciones3() {
	X := -1
	if X > 0 {
		fmt.Print("es positivo")
	} else {
		fmt.Println("es nnegativo")
	}
}

func Condiciones4() {
	X := -1
	if X > 0 {
		fmt.Print("es positivo")
	} else if X == 0 {
		fmt.Println("es zero")
	} else {
		fmt.Println("es negativo")
	}
}
func For() {
	for i := 0; i < 5; i++ {
		fmt.Println(i)
	}

}

func Rage() {
	nums := []int{1, 2, 3}
	for _, num := range nums {
		fmt.Print(num)
	}
}

func Switch() {

	day := 3
	switch day {
	case 1:
		fmt.Print("Monday")
	case 2:
		fmt.Println("Tuesday")
	default:
		fmt.Println("Other day")
	}
}

func Switch2() {
	letter := "a"
	switch letter {
	case "a", "e", "i", "o", "u":
		fmt.Print("vocal")
	default:
		fmt.Println("Consonante")
	}
}

func usoStruct1() {
	p := Persona{
		Nombre: "Eloy",
		Edad:   99,
	}
	fmt.Println(p)
}

func (r Rectangulo) area() float64 {
	return r.height * r.Width / 2
}

func Usodego() {
	go Saludar() //Lo convierte en una
	// tarea asincrono
	time.Sleep(time.Second)
	fmt.Print("main funcioona comoleted")
}

func Saludar() {
	fmt.Println("Hola desde foroutine")
}

func UsoDeChanal() {
	ch := make(chan int)
	go func() {
		ch <- 42
	}()
	val := <-ch
	print(val)
}

func UsoDeChanal2() {
	ch2 := make(chan string, 2)
	ch2 <- "Hello"
	ch2 <- "World"
	fmt.Println(<-ch2) //Output : hello
	fmt.Println(<-ch2) //Output : Word
}

func UsoDeSelect() {
	cha3 := make(chan string)
	cha4 := make(chan string)
	go func() { cha3 <- "channel 1" }()
	go func() { cha4 <- "channel 2" }()
	select {
	case msg1 := <-cha3:
		fmt.Print(msg1)
	case msg2 := <-cha4:
		fmt.Print(msg2)
	}
}

func UsosdeMap() {
	//muy utiles con consulta de datos en base de datos (json)
	m := map[string]int{"manzana": 2, "banana": 3}
	fmt.Print(m["manzana"]) //ouput2
}

// --------practica  con interface
func (p Perro) Hablar() string {
	return "Wuuf!!"
}

func UsoDeInterface1() {
	var p Hablador = Perro{}
	fmt.Print(p.Hablar())
}

func UsoDeInterface2() {
	InmprimirCualquiercosa(21)
	InmprimirCualquiercosa("si")
	InmprimirCualquiercosa(3.13)

}

func InmprimirCualquiercosa(v interface{}) {
	fmt.Println(v)
}

func UsodeGointo() {
	fmt.Println("Antes de go to")
	goto End
	fmt.Println("Esto no se ejecuta")
End:
	fmt.Println("Despues de goto")
}
