package sum1 

import (
	"reflect"
	"testing"
)

func TestSum(t *testing.T) {
	t.Run("sum of positive numbers", func(t *testing.T) {
		got := Sum([]int{0,2} , []int{2,9})
		want := []int{2,11}
		if !reflect.DeepEqual(got ,want) {
			t.Errorf("got %v want %v", got, want)
		}
	})
	t.Run("sum of empty numbers", func(t *testing.T) {
		got := Sum([]int{} , []int{1,3})
		want := []int{0,4}
		if !reflect.DeepEqual(got ,want) {
			t.Errorf("got %v want %v", got, want)
		}
	})
}