package main

import "fmt"


type A interface {
	 foo()
}

type B interface {
	A
	bar()
}

type MyStruct struct{}

func (m *MyStruct) foo(){
	fmt.Println("Foo is called")
}

func (m *MyStruct) bar() {
	fmt.Println("Bar is called")
}

func main(){
	fmt.Println("Hii")

    var b B = &MyStruct{}

	b.bar()
	b.foo()
}