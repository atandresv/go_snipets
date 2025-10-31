// golangtest
package main

import (
	"fmt"
)

func main() {
	var pi float32 = 3.14159
	var diameter float32 = 12.0
	var area float32
	area = pi * (diameter / 2.0) * (diameter / 2.0)
	fmt.Println("Area: ", area)
}
