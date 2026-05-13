package main

import "fmt"

func main() {
	fmt.Println("maps ==========")

	// var m map[string]int
	// fmt.Println(m == nil)

	// var name_map = map[string]int{
	// 	"nextech": 1,
	// 	"nex":     2,
	// }
	// fmt.Println(name_map)

	// age_map := map[string]int{
	// 	"intexlabs": 45,
	// }
	// age_map["nextech"] = 36
	// age_map["nex"] = 45
	// fmt.Println(age_map)

	salary_map := make(map[string]int)
	salary_map["nextech"] = 100000
	salary_map["nex"] = 200000
	fmt.Println(salary_map)
	delete(salary_map, "nex")
	fmt.Println(salary_map)

	// if val, ok := salary_map["nex"]; ok {
	// 	fmt.Println("nex salary: ", val)
	// } else {
	// 	fmt.Println("nex salary not found")
	// }

	// val, ok := salary_map["nextech"]
	// if ok {
	// 	fmt.Println("nextech salary: ", val)
	// 	fmt.Println("ok value:", ok)
	// }

	status := make(map[string]int)
	status["active"] = 1
	status["pending"] = 2
	status["inactive"] = 3

	deactivate := status["deactivate"]
	fmt.Println("deactivate status: ", deactivate)
	fmt.Println("length of map", len(status))
	clear(status)
	fmt.Println("length of map after clear", len(status))
	fmt.Println("status map after clear: ", status)
	fmt.Println("status map is nil: ", status == nil)

	// for key, value := range status {
	// 	fmt.Printf("key: %s, value: %d\n", key, value)
	// }

	// for key := range status {
	// 	fmt.Printf("key: %s\n", key)
	// }

	// for _, value := range status {
	// 	fmt.Printf("value: %d\n", value)
	// }

}
