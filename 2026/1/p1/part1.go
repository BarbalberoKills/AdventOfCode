package p1

import (
	"fmt"
)

type Box struct {
	key    string
	amount int
}

func Solve(input string) int {
	testSlice := []string{"2", "3", "5", "7", "11", "13", "5", "33", "2", "5", "7", "5", "2", "5"}
	m := Classifier(testSlice)
	Ordered(m)
	var password int
	return password
}

func Classifier(list []string) []Box {
	// commons map[string]int
	commons := []Box{}
	for k, v := range  {
		// fmt.Println("ELEMENT " + list[i])
		commons = append(commons, Box{})
		commons[list[i]] += 1
	}
	return commons
}

func Ordered(m map[string]int) map[string]int {
	for k, v := range m {
		fmt.Printf("key id %s, value is %v \n", k, v)
	}

	return map[string]int{}
}
