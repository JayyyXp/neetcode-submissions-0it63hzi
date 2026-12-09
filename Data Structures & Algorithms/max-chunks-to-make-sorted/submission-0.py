class Solution:
    def maxChunksToSorted(self, arr: List[int]) -> int:
        
        need = set()
        seen = set()
        ans = 0
        for i, n in enumerate(arr):
            need.add(i)
            seen.add(n)

            if need == seen:
                ans += 1
                need = set()
                seen = set()
        return ans