class Solution:
    def countTriplets(self, arr: List[int]) -> int:
        
        # A = arr[i] + arr[i+1] + ... + arr[j-1]
        # B = arr[j] + arr[j+1] + ... + arr[k]
        # WANT: A = B
        #       A xor B = B xor B
        #       A xor B = 0
        #       A xor B = arr[i] + arr[i+1] + ... + arr[k]
        
        ans = 0
        N = len(arr)
        for i in range(N-1):
            xor = 0
            for k in range(i, N):
                xor ^= arr[k]
                if xor == 0:
                    ans += k - i
        return ans