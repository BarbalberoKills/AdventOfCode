package p1

import (
	"fmt"
	"sort"
)

func Solve(input string) int {
	testSlice := []string{"2", "3", "5", "7", "11", "13", "5", "33", "2", "5", "7", "5", "2", "5"}
	m := Classifier(testSlice)
	o := Ordered(m)
	count := 0
	Total := 1
	for key := range o {
		if count >= 3 {
			break
		}
		Total = Total * o[key]
		fmt.Printf("key id %s, value is %v \n", key, o[key])
		count++
	}
	return Total
}

func Classifier(list []string) map[string]int {
	commons := map[string]int{}
	for _, element := range list {
		// fmt.Println("ELEMENT " + list[i])
		commons[element] += 1
	}
	return commons
}

func Ordered(m map[string]int) map[string]int {
	keys := []string{}
	for key := range m {
		keys = append(keys, key)
	}

	sort.SliceStable(keys, func(i, j int) bool{
		return m[keys[i]] > m[keys[j]]
	})

	orderedMap := map[string]int{}
	for _, key := range keys {
        orderedMap[key] = m[key]
		// fmt.Printf("orderedMap key id %s, value is %v \n", key, orderedMap[key])
	}
	return orderedMap
}
