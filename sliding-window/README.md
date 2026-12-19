# Sliding Window in Go

## 1. Problem breakdown (how to recognize it)

A sliding window problem usually has these traits:

- The input is a **linear sequence**: an array, string, or list.
- You need something about a **contiguous** subarray or substring, such as its max sum, longest length, shortest length, or count.
- The window has a **condition**: size = k, no duplicates, sum ≥ target, at most K distinct characters, and so on.

**Keywords:** "subarray", "substring", "contiguous", "longest", "shortest", "at most K", "window of size k".

**Brute force vs. window**

- Brute force checks every `(i, j)` pair and recomputes each one from scratch. That is O(n²) or O(n³).
- The window keeps the state of the current range and **updates it incrementally**. It adds one element on the right and removes one on the left. That is O(n).

**Breakdown steps for any problem:**

1. What is the window? Define `left` and `right`.
2. What state do I track? A sum, a count, a frequency map, or a last-seen index.
3. When is the window valid or invalid?
4. When do I record an answer? Record it when the window is valid, or just before or after shrinking.

## 2. The patterns in simple words

| Pattern | Simple idea | Example |
| --- | --- | --- |
| **Fixed size** | The window is always k wide. Slide it by adding the new element and dropping the old one. | Max sum of k consecutive elements |
| **Variable, longest** | Grow the right side. If the window becomes invalid, shrink the left side until it is valid again. Record the max length. | Longest substring without repeating characters |
| **Variable, shortest** | Grow the right side until the window is valid. Then shrink the left side as much as you can while it stays valid. Record the min length. | Smallest subarray with sum ≥ target |
| **Window + frequency map** | Track character counts in the window to check validity. | Longest substring with at most K distinct characters, or find anagrams |

**Mental picture:** a caterpillar. The head (`right`) always moves forward. The tail (`left`) moves forward only when needed. Neither pointer ever moves backward, so each element is visited at most twice and the total work is O(n).

**General template (variable window):**

```
left = 0
for right in 0..n-1:
    add arr[right] to window state
    while window is invalid (or valid, for "shortest"):
        remove arr[left] from window state
        left++
    update answer using window size (right - left + 1)
```

## 3. Approach in Go

### a) Fixed window: max sum of subarray of size k

```go
func maxSumK(nums []int, k int) int {
	if k <= 0 || len(nums) < k {
		return 0
	}
	sum := 0
	for i := 0; i < k; i++ { // build the first window
		sum += nums[i]
	}
	best := sum
	for i := k; i < len(nums); i++ {
		sum += nums[i] - nums[i-k] // add the new element, drop the old one
		best = max(best, sum)
	}
	return best
}
```

- Time is O(n) and space is O(1).
- `max` and `min` are built in from Go 1.21.

### b) Variable window, longest: longest substring without repeating characters

```go
func lengthOfLongestSubstring(s string) int {
	count := make(map[byte]int)
	left, best := 0, 0
	for right := 0; right < len(s); right++ {
		count[s[right]]++
		for count[s[right]] > 1 { // invalid: duplicate, so shrink
			count[s[left]]--
			left++
		}
		best = max(best, right-left+1)
	}
	return best
}
```

- Time is O(n) and space is O(min(n, charset)).
- For Unicode, use `[]rune(s)` instead of bytes.

### c) Variable window, shortest: smallest subarray with sum ≥ target

```go
func minSubArrayLen(target int, nums []int) int {
	left, sum := 0, 0
	best := len(nums) + 1 // sentinel meaning "not found"
	for right, v := range nums {
		sum += v
		for sum >= target { // valid: try to shrink and keep it valid
			best = min(best, right-left+1)
			sum -= nums[left]
			left++
		}
	}
	if best == len(nums)+1 {
		return 0
	}
	return best
}
```

- This only works with **non-negative** numbers. With negatives, the sum is not monotonic, so you need prefix sums or a deque instead.

### d) Window + map: longest substring with at most K distinct characters

```go
func longestKDistinct(s string, k int) int {
	count := make(map[byte]int)
	left, best := 0, 0
	for right := 0; right < len(s); right++ {
		count[s[right]]++
		for len(count) > k {
			count[s[left]]--
			if count[s[left]] == 0 {
				delete(count, s[left]) // needed so len(count) is accurate
			}
			left++
		}
		best = max(best, right-left+1)
	}
	return best
}
```

## Common pitfalls

- Forgetting to `delete` a key from the map when its count reaches 0. This breaks `len(map)` checks.
- Off-by-one on window size. It is `right - left + 1`.
- Using a sliding window when the array has negative numbers and the condition is a sum.
- Mixing up when to record the answer. For "longest", record after shrinking. For "shortest", record inside the shrink loop.

## Practice order (LeetCode)

1. Maximum Average Subarray I (643), fixed window.
2. Longest Substring Without Repeating Characters (3), variable, longest.
3. Minimum Size Subarray Sum (209), variable, shortest.
4. Longest Repeating Character Replacement (424), window + frequency.
5. Permutation in String (567) / Find All Anagrams (438), fixed window + frequency.
6. Fruit Into Baskets (904), at most K distinct, K=2.
7. Minimum Window Substring (76), the hard classic.

# 424. Longest Repeating Character Replacement

## 1. Problem breakdown

**What is asked:** Find the longest substring that can become all one letter, using at most `k` replacements.

**Key insight:** For any window, the cheapest way to make it uniform is to keep the **most frequent** character and replace all the others.

```
replacements needed = window size - count of most frequent char
```

So a window is **valid** when:

```
(right - left + 1) - maxFreq <= k
```

**Why it is a sliding window problem:**

- It is about a contiguous substring.
- It asks for the longest one.
- It has a clear valid/invalid condition, as in "longest, variable window".

**Window setup:**

| Question | Answer |
| --- | --- |
| Window | `s[left..right]` |
| State | `count[26]` of letters in the window, plus `maxFreq` |
| Valid when | `size - maxFreq <= k` |
| Answer | The max window size seen |

## 2. Pattern in simple words

This is the **variable window, longest** pattern:

1. Grow `right` and add the new letter to the counts.
2. Update `maxFreq`, the highest count of any letter in the window.
3. If the window needs more than `k` replacements, it is invalid. Remove `s[left]` from the counts and move `left` forward.
4. Record the window size.

**The trick:** `maxFreq` is **never decreased** when we shrink, so it can be stale. That is fine. The answer only improves when the window grows, and that needs a **larger** `maxFreq` than we have seen before. A stale `maxFreq` can never produce a falsely larger answer.

Because of this, the window never shrinks. It either grows by one or slides right by one. The `if` can therefore replace the `while`.

## 3. Solution in Go

```go
func characterReplacement(s string, k int) int {
	var count [26]int
	left, maxFreq, best := 0, 0, 0

	for right := 0; right < len(s); right++ {
		idx := s[right] - 'A'
		count[idx]++
		maxFreq = max(maxFreq, count[idx])

		// invalid: too many replacements needed, so slide left by one
		if (right-left+1)-maxFreq > k {
			count[s[left]-'A']--
			left++
		}
		best = max(best, right-left+1)
	}
	return best
}
```

**Complexity:** Time is O(n). Space is O(1), because the array has 26 slots.

**Version with a `while` loop (easier to reason about):** recompute the max over the 26 letters inside the loop. It is slightly slower (O(26·n)), but it has no stale-value subtlety.

```go
for (right-left+1)-maxOf(count) > k {
	count[s[left]-'A']--
	left++
}
```

## 4. Dry run: `s = "AABABBA"`, `k = 1`

| right | char | counts | maxFreq | size - maxFreq | action | window | best |
| --- | --- | --- | --- | --- | --- | --- | --- |
| 0 | A | A1 | 1 | 0 | ok | `A` | 1 |
| 1 | A | A2 | 2 | 0 | ok | `AA` | 2 |
| 2 | B | A2 B1 | 2 | 1 | ok | `AAB` | 3 |
| 3 | A | A3 B1 | 3 | 1 | ok | `AABA` | 4 |
| 4 | B | A3 B2 | 3 | 2 > 1 | drop `s[0]=A`, left=1 | `ABAB` | 4 |
| 5 | B | A2 B3 | 3 | 2 > 1 | drop `s[1]=A`, left=2 | `BABB` | 4 |
| 6 | A | A2 B2 | 3 | 2 > 1 | drop `s[2]=B`, left=3 | `ABBA` | 4 |

The result is **4** ✅.

## 5. Pitfalls

- Forgetting that `maxFreq` is the **count inside the window**, not the whole string.
- Using `maxFreq - size` (negative) instead of `size - maxFreq`.
- Recording `best` before fixing an invalid window, which gives an answer that is too large.
- Worrying that the stale `maxFreq` is a bug. It is not, as explained in section 2.