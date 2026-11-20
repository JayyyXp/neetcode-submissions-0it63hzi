class Solution:
    def maxScore(self, s: str) -> int:
        counter = Counter(s)

        right = counter["1"]
        left = 0

        ans = 0

        for i, c in enumerate(s):
            if i == len(s) - 1:
                break
            if c == "0":
                left += 1
            else:
                right -= 1
            #print(left, right, left + right)
            ans = max(ans, left + right)
        return ans