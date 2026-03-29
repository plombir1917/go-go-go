package main

import "fmt"

func main() {
	var x []int
	fmt.Println(x)
	fmt.Println(cap(x), len(x))

	x = append(x, 0)
	fmt.Println(x)
	fmt.Println(cap(x), len(x))

	x = append(x, 1)
	x = append(x, 2)
	y := append(x, 3)     // y ссылается на тот же массив, что и x так как добавляет элемент который вмещает cap x
	fmt.Println(x, y)     // НО x не знает о добавленном элементе, и имеет len == 3
	fmt.Println(x[:4], y) // при этом, ссылатеся на тот же массив и можно обновить x явно
}
