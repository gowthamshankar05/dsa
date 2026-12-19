package slidingWindow

// https://leetcode.com/problems/longest-substring-without-repeating-characters/description/

func lengthOfLongestSubstring(s string) int {
	charmap := make(map[byte]int)
	left, best := 0, 0

	for right := 0; right < len(s); right++ {
		charmap[s[right]]++
		for charmap[s[right]] > 1 {
			charmap[s[left]]--
			left++
		}
		best = max(best, right-left+1)
	}
	return best
}
