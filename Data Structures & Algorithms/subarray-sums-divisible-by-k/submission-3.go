func subarraysDivByK(nums []int, k int) int {
    prefixSum := 0 
	res := 0 
	cnt := make([]int, k)
	cnt[0] = 1

	for _, x := range nums {
		prefixSum = (prefixSum + x % k + k ) %k 
		res+= cnt[prefixSum]
		cnt[prefixSum]++
	}

	return res
}