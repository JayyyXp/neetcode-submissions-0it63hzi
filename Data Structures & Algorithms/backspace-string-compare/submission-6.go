import "iter"
func backspaceCompare(s string, t string) bool {
	
	validChars := func(str string) iter.Seq[byte] {
		return func(yield func(byte) bool) {
			skip := 0
			for i := len(str)-1; i > -1; i-- {
				if str[i] == '#' {
					skip++
				} else if skip > 0 {
					skip--
				} else if !yield(str[i]) {
					return // caller stopped early
				}
			}
		}
	}

	nextS, stopS := iter.Pull(validChars(s))
	defer stopS()
	nextT, stopT := iter.Pull(validChars(t))
	defer stopT()

	for {
		cs, okS := nextS()
		ct, okT := nextT()
		if okS != okT || cs != ct {
			return false
		}
		if !okS {
			return true
		}
	}
}
