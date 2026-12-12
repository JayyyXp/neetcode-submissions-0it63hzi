func isSubsequence(s string, t string) bool {
	lenS := len(s)
	if lenS == 0 {
		return true
	}
	j := 0
	for i, _ := range t {
		if s[j] == t[i] {
			j++
		}
		if j == lenS {
			return true 
		}
	}
	return j == lenS
}
