impl Solution {
    pub fn max_score(s: String) -> i32 {
        let s: Vec<char> = s.chars().collect();
        let mut right = s.iter().filter(|c| **c == '1').count() as i32;
        let mut left = 0;
        let mut ans:i32 = 0;

        for i in 0..s.len()-1 {
            if s[i] == '0' {
                left += 1
            } else {
                right -= 1
            }
            ans = ans.max(left + right)
        }

        return ans
    }
}