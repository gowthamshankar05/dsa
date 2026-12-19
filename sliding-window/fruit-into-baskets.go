package slidingWindow

// https://leetcode.com/problems/fruit-into-baskets/description/

func totalFruit(fruits []int) int {
	fruitType := make(map[int]int, 2)
	left, best := 0, 0

	for right := 0; right < len(fruits); right++ {
		fruitType[fruits[right]]++
		for len(fruitType) > 2 {
			fruitType[fruits[left]]--
			if fruitType[fruits[left]] == 0 {
				delete(fruitType, fruits[left])
			}
			left++
		}
		best = max(best, right-left+1)
	}

	return best
}
