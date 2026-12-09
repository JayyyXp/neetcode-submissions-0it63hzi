import "maps"

func maxChunksToSorted(arr []int) int {


	seen := map[int]struct{}{}
	need := map[int]struct{}{}
	ans := 0

	for i, n := range arr {
		seen[n] = struct{}{}
		need[i] = struct{}{}

		if maps.Equal(seen, need) {
			ans++
			seen = map[int]struct{}{}
			need = map[int]struct{}{}
		}
	}
	return ans
}
