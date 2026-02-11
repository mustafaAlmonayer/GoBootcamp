package mac

import (
	"fmt"
	"sync"
)

type person struct {
	name string
	age  int
}

func syncPool() {
	var pool = sync.Pool{
		New: func() any {
			fmt.Println("Create new person")
			return &person{}
		},
	}

	person1 := pool.Get().(*person)
	person1.name = "Alice"
	person1.age = 30
	fmt.Printf("Person 1: %+v\n", person1)

	pool.Put(person1)

	person2 := pool.Get().(*person)
	fmt.Printf("Person 2: %+v\n", person2)

	person3 := pool.Get().(*person)
	fmt.Printf("Person 3: %+v\n", person3)

	pool.Put(person2)
	pool.Put(person3)

	person4 := pool.Get().(*person)
	fmt.Printf("Person 4: %+v\n", person4)

	person5 := pool.Get().(*person)
	fmt.Printf("Person 5: %+v\n", person5)

}
