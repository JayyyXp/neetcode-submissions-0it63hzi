class Solution:
    def backspaceCompare(self, s: str, t: str) -> bool:
        
        def nextValid(s):
            skip = 0
            for c in reversed(s):
                if c == '#':
                    skip += 1
                elif skip > 0:
                    skip -= 1
                else:
                    yield c


        return all(a==b for a,b in zip_longest(nextValid(s), nextValid(t), fillvalue=object()))