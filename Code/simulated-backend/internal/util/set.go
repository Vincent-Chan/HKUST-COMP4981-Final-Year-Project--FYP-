package util

// return elements that only exist in slice1 but not in slice2
func SetDifference(slice1, slice2 []int) []int {
	// Create a map to hold elements of slice2
	set2 := make(map[int]struct{})

	// Populate the map with elements from slice2
	for _, elem := range slice2 {
		set2[elem] = struct{}{}
	}

	// Create a slice to hold the result
	result := []int{}

	// Iterate through slice A and add elements not in slice B to the result
	for _, elem := range slice1 {
		if _, found := set2[elem]; !found {
			result = append(result, elem)
		}
	}

	return result
}
