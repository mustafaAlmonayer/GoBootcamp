package advanced

import (
	"fmt"
	"reflect"
)

// type person struct {
// 	// To change using reflection, fields must be exported
// 	Name string
// 	age  int
// }

type Greeter struct{}

func (g Greeter) Greet(name string) string {
	return "Hello, " + name
}

func reflectExp() {
	// ========== Methods Reflection Example ==========

	g := Greeter{}
	t := reflect.TypeOf(g)
	v := reflect.ValueOf(g)

	fmt.Println("Value:", v)

	fmt.Println("Type:", t)
	for i := range t.NumMethod() {
		method := t.Method(i)
		fmt.Printf("Method %d: %s\n", i, method.Name)
	}

	m := v.MethodByName("Greet")
	results := m.Call([]reflect.Value{reflect.ValueOf("World")})
	fmt.Println("Greet Result:", results[0].String())

	// ========== Struct Field Reflection Example ==========
	// p := person{Name: "Alice", age: 30}
	// v := reflect.ValueOf(p)

	// for i := range v.NumField() {
	// 	fmt.Printf("Field %d: %v\n", i, v.Field(i))

	// }

	// v1 := reflect.ValueOf(&p).Elem()
	// numField := v1.FieldByName("Name")
	// if numField.CanSet() {
	// 	numField.SetString("Jane")
	// }
	// fmt.Println(p)

	// ========== Basic Type Reflection Example ==========

	// x := 42
	// v := reflect.ValueOf(x)
	// t := v.Type()

	// fmt.Println("value:", v)
	// fmt.Println("Type:", t)
	// fmt.Println("Kind:", t.Kind())
	// fmt.Println("Is Int:", t.Kind() == reflect.Int)
	// fmt.Println("Is Zero:", v.IsZero())

	// y := 10
	// v1 := reflect.ValueOf(&y).Elem()
	// v2 := reflect.ValueOf(&y)
	// t1 := v1.Type()
	// t2 := v2.Type()
	// fmt.Println("value 1:", v1)
	// fmt.Println("value 2:", v2)
	// fmt.Println("Type 1:", t1)
	// fmt.Println("Kind 1:", t1.Kind())
	// fmt.Println("Type 1:", t2)
	// fmt.Println("Kind 2:", t2.Kind())
	// v1.SetInt(18)
	// fmt.Println("Modified y:", y)
	// fmt.Println("Modified v1:", v1)

	// var itf interface{} = "hello"
	// v3 := reflect.ValueOf(itf)
	// fmt.Println("V3 Type", v3.Type())
	// fmt.Println("V3 Kind", v3.Type().Kind())
	// if v3.Kind() == reflect.String {
	// 	fmt.Println("String value:", v3.String())
	// }
}
