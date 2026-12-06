package main
import "fmt"

func main() {
	// array
	var array1 [3]int
	array1[0] = 10
	array1[1] = 20
	array1[2] = 30
	fmt.Println(array1)
	
	// slice
	slice1 := []int{10, 20, 30}
	fmt.Println(slice1)

	// map
	map1 := map[string]int{
		"satu": 1,
		"dua": 2,
		"tiga": 3,
	}
	fmt.Println(map1)
}