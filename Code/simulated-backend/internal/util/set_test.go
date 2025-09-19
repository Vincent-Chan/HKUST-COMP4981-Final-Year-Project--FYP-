package util

import (
	"reflect"
	"testing"
)

func TestSetDifference(t *testing.T) {
	assertCorrectMessage := func(t testing.TB, got, want []int) {
		t.Helper()
		if !reflect.DeepEqual(got, want) {
			t.Errorf("got %v ; want %v", got, want)
		}
	}

	// test case 1: check if return empty slice for equal sets
	t.Run("slice1 = slice 2", func(t *testing.T) {
		slice1 := []int{1, 2, 3}
		slice2 := []int{1, 2, 3}
		got := SetDifference(slice1, slice2)
		want := []int{}
		assertCorrectMessage(t, got, want)
	})

	// test case 2: check if return correct non-empty slice if slice1 have unique value
	t.Run("unique slice1", func(t *testing.T) {
		slice1 := []int{1, 2, 3}
		slice2 := []int{1}
		got := SetDifference(slice1, slice2)
		want := []int{2, 3}
		assertCorrectMessage(t, got, want)
	})

	// test case 3: check if return correct non-empty slice if slice2 is empty
	t.Run("non-empty slice1 + empty slice2", func(t *testing.T) {
		slice1 := []int{1, 2, 3}
		slice2 := []int{}
		got := SetDifference(slice1, slice2)
		want := []int{1, 2, 3}
		assertCorrectMessage(t, got, want)
	})

	// test case 4: check if return empty slice if slice1 is empty
	t.Run("empty slice1 + non-empty slice2", func(t *testing.T) {
		slice1 := []int{}
		slice2 := []int{1, 2, 3}
		got := SetDifference(slice1, slice2)
		want := []int{}
		assertCorrectMessage(t, got, want)
	})

	// test case 5: check if return empty slice if slice2 have unique value
	t.Run("unique slice2", func(t *testing.T) {
		slice1 := []int{1}
		slice2 := []int{1, 2, 3}
		got := SetDifference(slice1, slice2)
		want := []int{}
		assertCorrectMessage(t, got, want)
	})

	// test case 6: check if return correct non-empty slice if both slice1 and slice2 have unique value
	t.Run("unique slice2 + unique slice2", func(t *testing.T) {
		slice1 := []int{1, 2, 3}
		slice2 := []int{1, 4, 5}
		got := SetDifference(slice1, slice2)
		want := []int{2, 3}
		assertCorrectMessage(t, got, want)
	})
}
