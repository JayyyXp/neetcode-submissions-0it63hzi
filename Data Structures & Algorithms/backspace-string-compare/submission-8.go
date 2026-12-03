func backspaceCompare(s string, t string) bool {
	
	validChars := func(str string) func() (byte, bool) {
		skip := 0
		i := len(str)-1
		return func() (byte, bool) {
			for ; i > -1; i-- {
				if str[i] == '#' {
					skip++
				} else if skip > 0 {
					skip--
				} else {
					defer func() { i-- }()
					return str[i], true
				}
			}
			return 0, false
		}
	}

	nextS := validChars(s)
	nextT := validChars(t)

	for {
		cs, okS := nextS()
		ct, okT := nextT()
		if !okS || !okT {
			return cs == ct 
		}
		if cs != ct {
			return false
		}
	}
}
