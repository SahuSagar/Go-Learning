package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
)

type Manas struct {
	Name     string `json:"name" validate:"required,name,min=3,max=20"`
	Age      int    `json:"age"`
	Password string `json:"-"`
	Internal string `json:"-"` // this field will be ignored during JSON marshalling
}

type Todo struct {
	UserId    int    `json:"userId"`
	ID        int    `json:"id"`
	Title     string `json:"title"`
	Completed bool   `json:"completed"`
}

func main() {
	fmt.Println("json in golang =======")

	// bolB, _ := json.Marshal(true)
	// fmt.Println(string(bolB))

	// intB, _ := json.Marshal(1)
	// fmt.Println(string(intB))

	// fltB, _ := json.Marshal(2.34)
	// fmt.Println(string(fltB))

	// strB, _ := json.Marshal("gopher")
	// fmt.Println(string(strB))

	// slcD := []string{"apple", "peach", "pear"}
	// slcB, _ := json.Marshal(slcD)
	// fmt.Println(string(slcB))

	// mapD := map[string]int{"apple": 5, "lettuce": 7}
	// fmt.Println("map=======", mapD)
	// mapB, _ := json.Marshal(mapD)
	// fmt.Println(string(mapB))

	// mn := Manas{Name: "Manas", Age: 30, Password: "secret", Internal: "internal data"}
	// result, err := json.MarshalIndent(mn, "", "\t")
	// if err != nil {
	// 	fmt.Println("Error marshalling Manas:", err)
	// } else {
	// 	fmt.Printf("%s\n", result)
	// }

	url := "https://jsonplaceholder.typicode.com/todos/1"

	resp, err := http.Get(url)

	if err != nil {
		log.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusOK {
		// bodyBytes, err := io.ReadAll(resp.Body)
		// if err != nil {
		// 	log.Fatal(err)
		// }

		// fmt.Println(string(bodyBytes))

		// convert to struct using json.Unmarshal and json.NewDocoder

		// result := Todo{}
		// json.Unmarshal(bodyBytes, &result)
		// fmt.Println(result)
		// fmt.Printf("%+v\n", result)

		rs := Todo{}
		decoder := json.NewDecoder(resp.Body)
		decoder.DisallowUnknownFields()

		if err := decoder.Decode(&rs); err != nil {
			log.Fatal(err)
		}
		fmt.Printf("Decoded ========%+v\n", rs)

		// convert to JSON and print to stdout using json.MarshalIndent and json.NewEncoder

		// encoder := json.NewEncoder(os.Stdout)
		// encoder.SetIndent("", "\t")
		// if err := encoder.Encode(rs); err != nil {
		// 	log.Fatal(err)
		// }

		if todo, err := json.MarshalIndent(rs, "", "\t"); err != nil {
			log.Fatal(err)
		} else {
			fmt.Printf("Marshalled ========%s\n", string(todo))
		}

	}

}
