package homework01

import (
	"sort"
	"strconv"
)

// 1. 只出现一次的数字
// 给定一个非空整数数组，除了某个元素只出现一次以外，其余每个元素均出现两次。找出那个只出现了一次的元素。
func SingleNumber(nums []int) int {
	// 遍历放入 map 中并计算数量
	countMap := make(map[int]int)
	for _, num := range nums {
		_, ok := countMap[num]
		if ok {
			countMap[num]++
		} else {
			countMap[num] = 1
		}
	}

	// 遍历出现 1 次的值
	for key, value := range countMap {
		if value == 1 {
			return key
		}
	}
	return 0
}

// 2. 回文数
// 判断一个整数是否是回文数
func IsPalindrome(x int) bool {
	str := strconv.Itoa(x)
	//左指针
	l := 0
	//右指针
	r := len(str) - 1

	// 遍历
	for i := 0; i < len(str); i++ {
		// 左右指针不相等，返回 false
		if str[l] != str[r] {
			return false
			// l r 没碰撞
		} else if l < r {
			l++
			r--
			continue
		} else {
			return true
		}
	}

	return false
}

// 3. 有效的括号
// 给定一个只包括 '(', ')', '{', '}', '[', ']' 的字符串，判断字符串是否有效
func IsValid(s string) bool {
	var stack []string
	// 有效组合
	validTuple := []string{"()", "{}", "[]"}

	// 遍历，有开放入栈，有闭那么此时栈顶必须有一个开，拼接之后是否有效
	for _, ch := range s {
		if ch == '(' || ch == '{' || ch == '[' {
			stack = append(stack, string(ch))
		} else {
			// 栈顶必须有元素
			if len(stack) == 0 {
				return false
			}

			// 拼接一对
			strTuple := stack[len(stack)-1] + string(ch)

			if isInSlice(strTuple, validTuple) {
				//出栈
				stack = stack[:len(stack)-1]
				continue
			} else {
				return false
			}
		}
	}

	// 遍历完后，所有的左右括号都成对，返回成功
	return true
}
func isInSlice(a string, list []string) bool {
	for _, b := range list {
		if b == a {
			return true
		}
	}
	return false
}

// 4. 最长公共前缀
// 查找字符串数组中的最长公共前缀
func LongestCommonPrefix(strs []string) string {

	// 第一个元素的字符，逐个其他元素的同位置字符比较
	for i := range strs[0] {
		for j := 1; j < len(strs); j++ {
			// 不相等，返回截至目前相等的字符串
			if strs[0][i] != strs[j][i] {
				return strs[0][:i]
			}
		}
	}
	// 都和第一个相等
	return strs[0]
}

// 5. 加一
// 给定一个由整数组成的非空数组所表示的非负整数，在该数的基础上加一
func PlusOne(digits []int) []int {
	length := len(digits)
	//最后一位加一
	digits[length-1]++
	// 如果最后一位等于 10 ，前一位 + 1
	for i := len(digits) - 1; i >= 0; i-- {
		if digits[i] == 10 {
			digits[i] = 0
			if i != 0 {
				digits[i-1]++
			} else {
				oneSlice := []int{1}
				digits = append(oneSlice, digits...)
			}
		}
	}

	return digits
}

// 6. 删除有序数组中的重复项
// 给你一个有序数组 nums ，请你原地删除重复出现的元素，使每个元素只出现一次，返回删除后数组的新长度。
// 不要使用额外的数组空间，你必须在原地修改输入数组并在使用 O(1) 额外空间的条件下完成。
func RemoveDuplicates(nums []int) int {
	// 指针 p1 指向截至到目前不重复的元素
	// 指针 p2 快速迭代的元素，当 p1 != p2 时，p1 + 1 = p2, p1 指向 p1 +1 ,p2 继续迭代，最后返回 p1 + 1
	if len(nums) == 1 {
		return len(nums)
	}

	p1 := 0

	for i := 1; i < len(nums); i++ {
		p2 := nums[i]
		if nums[p1] != p2 {
			p1++
			nums[p1] = p2
		}
	}
	return p1 + 1
}

// 7. 合并区间
// 以数组 intervals 表示若干个区间的集合，其中单个区间为 intervals[i] = [starti, endi] 。
// 请你合并所有重叠的区间，并返回一个不重叠的区间数组，该数组需恰好覆盖输入中的所有区间。
func Merge(intervals [][]int) [][]int {
	// 按 start 排序
	sort.Slice(intervals, func(i, j int) bool {
		return intervals[i][0] < intervals[j][0]
	})

	// 结果切片
	intervalsResult := make([][]int, 0)

	currentInterval := intervals[0]
	for i := 1; i < len(intervals); i++ {
		//有重合部分,生成新的区间
		if currentInterval[1] >= intervals[i][0] {
			if currentInterval[1] <= intervals[i][1] {
				newInterval := []int{currentInterval[0], intervals[i][1]}
				currentInterval = newInterval
			}
		} else { //没有重合时，才放入返回值中
			intervalsResult = append(intervalsResult, currentInterval)
			currentInterval = intervals[i]
		}
	}

	// 放入当前
	intervalsResult = append(intervalsResult, currentInterval)
	return intervalsResult
}

// 8. 两数之和
// 给定一个整数数组 nums 和一个目标值 target，请你在该数组中找出和为目标值的那两个整数
func TwoSum(nums []int, target int) []int {
	hashMap := make(map[int]int)
	for i := 0; i < len(nums); i++ {
		if v, ok := hashMap[target-nums[i]]; ok {
			return []int{v, i}
		}

		hashMap[nums[i]] = i
	}

	var indexArray []int
	return indexArray
}
