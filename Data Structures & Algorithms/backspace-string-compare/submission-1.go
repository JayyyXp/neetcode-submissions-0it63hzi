func backspaceCompare(s string, t string) bool {
	
	shrink := func (s string) []byte {
		stack := []byte{}

		for _, r := range s {
			if r == '#' && len(stack) > 0 {
				stack = stack[:len(stack)-1]
			} else if r != '#' {
				stack = append(stack, byte(r))
			}
		}
		return stack
	}

	return string(shrink(s)) == string(shrink(t))
}
