package slidingWindow

// https://leetcode.com/problems/maximum-average-subarray-i/description/

func findMaxAverage(nums []int, k int) float64 {
	if k == 0 || len(nums) < k {
		return float64(0)
	}

	var sum, best int
	for i := 0; i < k; i++ {
		sum += nums[i]
	}
	best = sum

	for i := k; i < len(nums); i++ {
		sum += (nums[i]) - (nums[i-k])
		best = max(best, sum)
	}

	return float64(best) / float64(k)
}
