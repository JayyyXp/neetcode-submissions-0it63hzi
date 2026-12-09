func largestOddNumber(num string) string {

	N := len(num)
	for i := N-1; i >= 0; i-- {
		
		if num[i] & 1 == 1 {
			return num[:i+1]
		}
	} 
	return ""
}
