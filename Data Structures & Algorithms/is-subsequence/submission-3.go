func isSubsequence(s string, t string) bool {
	lenS := len(s)
	rs := []rune(s)
	if lenS == 0 {
		return true
	}
	j := 0
	for _, r := range t {
		if rs[j] == r {
			j++
		}
		if j == lenS {
			return true 
		}
	}
	return j == lenS
}
