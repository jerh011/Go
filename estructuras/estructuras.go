package estructuras

import "fmt"

type Person struct {
	Name string
	Age  int
}

func Main() {
	UsoDeArreglso()
	UsoDeArreglso2()
	UsoDeSlices()
	UsoDeSlice2()
	usoDeMAPS()
	UsoDeStruct()
	UsoDeChannels()
	UsoDePinters()
	UsoDePunteros2()
	UsoDePunteros3()
}

func UsoDeArreglso() {
	var arr [5]int //[0,0,0,0,0]
	arr[0] = 10    //[10,0,0,0,0]
	arr[1] = 20    //[10,20,0,0,0]
	//en en go los arreglos siempre se inician en cero

	fmt.Print(arr)    //imprime [10,20,0,0,0]
	fmt.Print(arr[1]) // imprime 20
}

func UsoDeArreglso2() {
	arr := []string{"GO", "Rust", "Python"}
	for i /*indice*/, v := range arr {
		fmt.Printf("Index %d: %s\n", i, v)
	}
}

func UsoDeSlices() {
	slice := []int{1, 2, 3}
	slice = append(slice, 4, 5)
	fmt.Print(slice) //imprime [1 2 3 4 5 6]
}

func UsoDeSlice2() {
	arr := [5]int{12, 20, 30, 40, 50}
	slice := arr[1:4]
	fmt.Print(slice) //output [20 30 40]
}

func usoDeMAPS() {
	// m := map[string]int{"apple": 2, "banana": 3}
	// fmt.Print(m["apple "]) //ouput2
	m := make(map[string]int)
	m["apple"] = 2
	m["bannana"] = 3
	fmt.Println(m["apple"])
}
func UsoDeStruct() {
	p := Person{Name: "jesus", Age: 26}
	nombre := p.Name
	fmt.Println(nombre)
	fmt.Print(p)
}

func UsoDeChannels() {
	ch := make(chan int)
	go func() {
		ch <- 42
	}()
	fmt.Print(<-ch)
}

func UsoDePinters() {
	x := 10
	p := &x
	fmt.Println(p)  //salida direccion de memoria
	fmt.Println(*p) //salida 10
}

func UsoDePunteros2() {
	x := 20
	p := &x
	*p = 50
	fmt.Println(x) //salida 50
}

//==========ejercicio de punteros 3
func UsoDePunteros3() {
	num := 10
	incrementarPorValor(num)
	fmt.Println("Despues de incrementPorValor:", num)

	incrementarPorPointer(&num)
	fmt.Println("despues de incrementporpinter ", num)

}
func incrementarPorValor(x int) {
	x = x + 1
	fmt.Println("Dentro de la fubncion:", x) //salida 11
}
func incrementarPorPointer(x *int) {
	*x = *x + 1
	fmt.Println("Dentro de la funcion", *x)
}

//======================
//================Ejecicio 4 de punteros por referencia =====================
type LargeStruct struct {
	Data [1000]int
	Name string
	ID   int
}

func processByValyue(ls LargeStruct) {
	fmt.Println("Procesando:", ls.Name)
}

func ProcessByPinter(ls *LargeStruct) {
	fmt.Println("Procesaando", ls.Name)
}

func UsoDePunteros4() {
	large := LargeStruct{
		Name: "Mi estructura grande",
		ID:   1,
	}
	processByValyue(large)
	ProcessByPinter(&large)
}
