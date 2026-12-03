func backspaceCompare(s string, t string) bool {
	
	shrink := func (s string) []byte {
		stack := []byte{}

		for i:=0; i<len(s); i++ {

			// compare s[i] (byte) to a '#' character constant
			// which has an ASCII value, compiler automatically mathces to byte
			if s[i] == '#' && len(stack) > 0 {
				stack = stack[:len(stack)-1]
			} else if s[i] != '#' {
				stack = append(stack, s[i])
			}
		}
		return stack
	}

	return string(shrink(s)) == string(shrink(t))
}
