package main

import "fmt"

func main() {
	var x []int

	x = append(x, 0)
	x = append(x, 1)
	x = append(x, 2)
	x = append(x, 3)

	y := append(x, 4) // y ссылается на новый массив, т.к. append добавляет пятый элемент в x, у которого cap == 4
	z := append(x, 5) // z также ссылается на новый массив

	fmt.Println(x, y, z)

}
