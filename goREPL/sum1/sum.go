package sum1


func SumSingle(a []int) int {
	sum := 0
	for _,v := range a{
		sum += v
	}
	return sum
}

func Sum(a, b []int) []int {
	var sum []int
	if len(a) == 0 {
		sum = append(sum, 0)
	} else {
		sum = append(sum, SumSingle(a))
	}
	if len(b) == 0 {
		sum = append(sum, 0)
	} else {
		sum = append(sum, SumSingle(b))
	}
	return sum
}