import (
	"sort"
)
func minMovesToSeat(seats []int, students []int) int {
	sort.Ints(seats)
	sort.Ints(students)

	abs := func(x int) int {
		if x < 0 {
			return -x
		}
		return x
	}

	ans := 0
	for i:=0; i<len(seats); i++ {
		ans += abs(seats[i] - students[i])
	}

	return ans
}
