package seed

import "Dnyansons/internal/models"

func codingChallengeExtraQuestions() []models.InterviewQuestion {
	return []models.InterviewQuestion{
		{
			Slug:       "challenge-go-binary-search",
			Category:   models.CategoryCodingChallenge,
			Title:      "Binary Search in Sorted Slice (Go)",
			Difficulty: "easy",
			Language:   "go",
			Tags:       []string{"binary-search", "arrays", "go"},
			Summary:    "Locate target index in O(log n) time or return -1 if absent.",
			Prompt:     "Implement `binarySearch(nums []int, target int) int` returning the 0-based index of `target`, or `-1` if not found.",
			StarterCode: `package main

import "fmt"

func binarySearch(nums []int, target int) int {
	// TODO: implement O(log n) binary search
	return -1
}

func main() {
	fmt.Println(binarySearch([]int{-1, 0, 3, 5, 9, 12}, 9))
	fmt.Println(binarySearch([]int{-1, 0, 3, 5, 9, 12}, 2))
	fmt.Println(binarySearch([]int{7}, 7))
}`,
			SolutionCode: `package main

import "fmt"

func binarySearch(nums []int, target int) int {
	lo, hi := 0, len(nums)-1
	for lo <= hi {
		mid := lo + (hi-lo)/2
		if nums[mid] == target {
			return mid
		}
		if nums[mid] < target {
			lo = mid + 1
		} else {
			hi = mid - 1
		}
	}
	return -1
}

func main() {
	fmt.Println(binarySearch([]int{-1, 0, 3, 5, 9, 12}, 9))
	fmt.Println(binarySearch([]int{-1, 0, 3, 5, 9, 12}, 2))
	fmt.Println(binarySearch([]int{7}, 7))
}`,
			ExpectedOutput: "4\n-1\n0",
			Explanation:    "Maintain inclusive `[lo, hi]` bounds and compute `mid := lo + (hi-lo)/2` to avoid integer overflow.",
			Hints:          []string{"Use `lo <= hi` and shrink half the search space each step."},
			TestCases:      []models.TestCase{{Name: "Sorted slice binary search", ExpectedOutput: "4\n-1\n0"}},
		},
		{
			Slug:       "challenge-go-max-subarray-kadane",
			Category:   models.CategoryCodingChallenge,
			Title:      "Maximum Subarray Sum (Kadane's Algorithm, Go)",
			Difficulty: "medium",
			Language:   "go",
			Tags:       []string{"dp", "arrays", "go"},
			Summary:    "Find the contiguous subarray with the largest sum in O(n) time.",
			Prompt:     "Implement `maxSubArray(nums []int) int` using Kadane's algorithm (including all-negative arrays).",
			StarterCode: `package main

import "fmt"

func maxSubArray(nums []int) int {
	// TODO: Kadane's O(n) algorithm
	return 0
}

func main() {
	fmt.Println(maxSubArray([]int{-2, 1, -3, 4, -1, 2, 1, -5, 4}))
	fmt.Println(maxSubArray([]int{-5, -2, -8}))
	fmt.Println(maxSubArray([]int{5, 4, -1, 7, 8}))
}`,
			SolutionCode: `package main

import "fmt"

func maxSubArray(nums []int) int {
	cur, best := nums[0], nums[0]
	for _, n := range nums[1:] {
		if cur+n > n {
			cur += n
		} else {
			cur = n
		}
		if cur > best {
			best = cur
		}
	}
	return best
}

func main() {
	fmt.Println(maxSubArray([]int{-2, 1, -3, 4, -1, 2, 1, -5, 4}))
	fmt.Println(maxSubArray([]int{-5, -2, -8}))
	fmt.Println(maxSubArray([]int{5, 4, -1, 7, 8}))
}`,
			ExpectedOutput: "6\n-2\n23",
			Explanation:    "Track `cur = max(n, cur+n)` and update `best = max(best, cur)` starting from `nums[0]` so all-negative inputs work properly.",
			Hints:          []string{"Initialize `cur` and `best` with `nums[0]`, not `0`."},
			TestCases:      []models.TestCase{{Name: "Mixed and negative subarrays", ExpectedOutput: "6\n-2\n23"}},
		},
		{
			Slug:       "challenge-go-top-k-frequent",
			Category:   models.CategoryCodingChallenge,
			Title:      "Top K Frequent Words Sorted by Frequency (Go)",
			Difficulty: "medium",
			Language:   "go",
			Tags:       []string{"hashmap", "sorting", "go"},
			Summary:    "Return the `k` most frequent strings ordered by descending count then lexicographically.",
			Prompt:     "Implement `topKWords(words []string, k int) []string` breaking frequency ties alphabetically.",
			StarterCode: `package main

import (
	"fmt"
	"sort"
)

func topKWords(words []string, k int) []string {
	_ = sort.Slice
	// TODO: count frequencies and sort by count DESC, word ASC
	return nil
}

func main() {
	fmt.Println(topKWords([]string{"go", "php", "go", "sql", "php", "go", "react"}, 2))
	fmt.Println(topKWords([]string{"b", "a", "b", "a", "c"}, 2))
}`,
			SolutionCode: `package main

import (
	"fmt"
	"sort"
)

func topKWords(words []string, k int) []string {
	freq := make(map[string]int)
	for _, w := range words {
		freq[w]++
	}
	uniq := make([]string, 0, len(freq))
	for w := range freq {
		uniq = append(uniq, w)
	}
	sort.Slice(uniq, func(i, j int) bool {
		if freq[uniq[i]] != freq[uniq[j]] {
			return freq[uniq[i]] > freq[uniq[j]]
		}
		return uniq[i] < uniq[j]
	})
	if k > len(uniq) {
		k = len(uniq)
	}
	return uniq[:k]
}

func main() {
	fmt.Println(topKWords([]string{"go", "php", "go", "sql", "php", "go", "react"}, 2))
	fmt.Println(topKWords([]string{"b", "a", "b", "a", "c"}, 2))
}`,
			ExpectedOutput: "[go php]\n[a b]",
			Explanation:    "Aggregate counts in a `map[string]int`, extract unique keys, and sort with primary key `freq DESC` and tie-breaker `word ASC`.",
			Hints:          []string{"Remember deterministic alphabetical tie-breaking when frequencies match."},
			TestCases:      []models.TestCase{{Name: "Top-K frequency and tie break", ExpectedOutput: "[go php]\n[a b]"}},
		},
		{
			Slug:       "challenge-go-longest-substring-unique",
			Category:   models.CategoryCodingChallenge,
			Title:      "Longest Substring Without Repeating Characters (Go)",
			Difficulty: "medium",
			Language:   "go",
			Tags:       []string{"sliding-window", "strings", "go"},
			Summary:    "Compute the length of the longest substring with all distinct characters in O(n).",
			Prompt:     "Implement `lengthOfLongestSubstring(s string) int` using a sliding window.",
			StarterCode: `package main

import "fmt"

func lengthOfLongestSubstring(s string) int {
	// TODO: sliding window with last-seen index map
	return 0
}

func main() {
	fmt.Println(lengthOfLongestSubstring("abcabcbb"))
	fmt.Println(lengthOfLongestSubstring("bbbbb"))
	fmt.Println(lengthOfLongestSubstring("pwwkew"))
	fmt.Println(lengthOfLongestSubstring(""))
}`,
			SolutionCode: `package main

import "fmt"

func lengthOfLongestSubstring(s string) int {
	last := make(map[rune]int)
	best, left := 0, 0
	runes := []rune(s)
	for right, ch := range runes {
		if prev, ok := last[ch]; ok && prev >= left {
			left = prev + 1
		}
		last[ch] = right
		if cur := right - left + 1; cur > best {
			best = cur
		}
	}
	return best
}

func main() {
	fmt.Println(lengthOfLongestSubstring("abcabcbb"))
	fmt.Println(lengthOfLongestSubstring("bbbbb"))
	fmt.Println(lengthOfLongestSubstring("pwwkew"))
	fmt.Println(lengthOfLongestSubstring(""))
}`,
			ExpectedOutput: "3\n1\n3\n0",
			Explanation:    "Advance `left = prev + 1` only when `prev >= left` so the window never slides backward.",
			Hints:          []string{"Check `prev >= left` before jumping `left` forward."},
			TestCases:      []models.TestCase{{Name: "Sliding window substrings", ExpectedOutput: "3\n1\n3\n0"}},
		},
		{
			Slug:       "challenge-go-lru-cache",
			Category:   models.CategoryCodingChallenge,
			Title:      "Implement an O(1) LRU Cache (Go)",
			Difficulty: "hard",
			Language:   "go",
			Tags:       []string{"design", "linked-list", "go"},
			Summary:    "Combine `map[int]*list.Element` and `container/list` for O(1) `Get` and `Put`.",
			Prompt:     "Implement `LRUCache` with `Get(key)` and `Put(key, val)` evicting the least-recently-used key when capacity is exceeded.",
			StarterCode: `package main

import (
	"container/list"
	"fmt"
)

type kv struct{ k, v int }

type LRUCache struct {
	cap   int
	ll    *list.List
	items map[int]*list.Element
}

func NewLRU(capacity int) *LRUCache {
	return &LRUCache{cap: capacity, ll: list.New(), items: make(map[int]*list.Element)}
}

func (c *LRUCache) Get(key int) int {
	// TODO
	return -1
}

func (c *LRUCache) Put(key, val int) {
	// TODO
}

func main() {
	c := NewLRU(2)
	c.Put(1, 10)
	c.Put(2, 20)
	fmt.Println(c.Get(1))
	c.Put(3, 30)
	fmt.Println(c.Get(2))
	fmt.Println(c.Get(3))
}`,
			SolutionCode: `package main

import (
	"container/list"
	"fmt"
)

type kv struct{ k, v int }

type LRUCache struct {
	cap   int
	ll    *list.List
	items map[int]*list.Element
}

func NewLRU(capacity int) *LRUCache {
	return &LRUCache{cap: capacity, ll: list.New(), items: make(map[int]*list.Element)}
}

func (c *LRUCache) Get(key int) int {
	el, ok := c.items[key]
	if !ok {
		return -1
	}
	c.ll.MoveToFront(el)
	return el.Value.(kv).v
}

func (c *LRUCache) Put(key, val int) {
	if el, ok := c.items[key]; ok {
		el.Value = kv{key, val}
		c.ll.MoveToFront(el)
		return
	}
	if c.ll.Len() >= c.cap {
		tail := c.ll.Back()
		if tail != nil {
			delete(c.items, tail.Value.(kv).k)
			c.ll.Remove(tail)
		}
	}
	c.items[key] = c.ll.PushFront(kv{key, val})
}

func main() {
	c := NewLRU(2)
	c.Put(1, 10)
	c.Put(2, 20)
	fmt.Println(c.Get(1))
	c.Put(3, 30)
	fmt.Println(c.Get(2))
	fmt.Println(c.Get(3))
}`,
			ExpectedOutput: "10\n-1\n30",
			Explanation:    "`container/list` maintains recency order (`MoveToFront` on hit, evict `Back()` on overflow) while `map` provides O(1) lookup.",
			Hints:          []string{"Use `c.ll.MoveToFront(el)` on both `Get` hits and `Put` updates."},
			TestCases:      []models.TestCase{{Name: "LRU eviction sequence", ExpectedOutput: "10\n-1\n30"}},
		},
		{
			Slug:       "challenge-go-reverse-linked-list",
			Category:   models.CategoryCodingChallenge,
			Title:      "Reverse a Singly Linked List Iteratively (Go)",
			Difficulty: "easy",
			Language:   "go",
			Tags:       []string{"linked-list", "pointers", "go"},
			Summary:    "Reverse node pointers in O(n) time and O(1) extra space.",
			Prompt:     "Implement `reverseList(head *Node) *Node` iteratively without allocating a slice.",
			StarterCode: `package main

import "fmt"

type Node struct {
	Val  int
	Next *Node
}

func reverseList(head *Node) *Node {
	// TODO: reverse pointers in O(1) space
	return head
}

func main() {
	n := &Node{1, &Node{2, &Node{3, &Node{4, nil}}}}
	for cur := reverseList(n); cur != nil; cur = cur.Next {
		fmt.Printf("%d ", cur.Val)
	}
}`,
			SolutionCode: `package main

import "fmt"

type Node struct {
	Val  int
	Next *Node
}

func reverseList(head *Node) *Node {
	var prev *Node
	for cur := head; cur != nil; {
		next := cur.Next
		cur.Next = prev
		prev = cur
		cur = next
	}
	return prev
}

func main() {
	n := &Node{1, &Node{2, &Node{3, &Node{4, nil}}}}
	for cur := reverseList(n); cur != nil; cur = cur.Next {
		fmt.Printf("%d ", cur.Val)
	}
}`,
			ExpectedOutput: "4 3 2 1",
			Explanation:    "Save `next := cur.Next`, flip `cur.Next = prev`, and advance `(prev, cur)` until `cur == nil`.",
			Hints:          []string{"Keep three pointers: `prev`, `cur`, and `next`."},
			TestCases:      []models.TestCase{{Name: "Reverse 1->2->3->4", ExpectedOutput: "4 3 2 1"}},
		},
		{
			Slug:       "challenge-go-coin-change-min",
			Category:   models.CategoryCodingChallenge,
			Title:      "Minimum Coin Change (Bottom-Up DP, Go)",
			Difficulty: "medium",
			Language:   "go",
			Tags:       []string{"dp", "algorithms", "go"},
			Summary:    "Compute the fewest coins needed to reach `amount`, or -1 if impossible.",
			Prompt:     "Implement `coinChange(coins []int, amount int) int` using bottom-up dynamic programming.",
			StarterCode: `package main

import "fmt"

func coinChange(coins []int, amount int) int {
	// TODO: bottom-up DP
	return -1
}

func main() {
	fmt.Println(coinChange([]int{1, 2, 5}, 11))
	fmt.Println(coinChange([]int{2}, 3))
	fmt.Println(coinChange([]int{1}, 0))
}`,
			SolutionCode: `package main

import "fmt"

func coinChange(coins []int, amount int) int {
	inf := amount + 1
	dp := make([]int, amount+1)
	for i := 1; i <= amount; i++ {
		dp[i] = inf
		for _, c := range coins {
			if c <= i && dp[i-c]+1 < dp[i] {
				dp[i] = dp[i-c] + 1
			}
		}
	}
	if dp[amount] > amount {
		return -1
	}
	return dp[amount]
}

func main() {
	fmt.Println(coinChange([]int{1, 2, 5}, 11))
	fmt.Println(coinChange([]int{2}, 3))
	fmt.Println(coinChange([]int{1}, 0))
}`,
			ExpectedOutput: "3\n-1\n0",
			Explanation:    "Let `dp[i]` be minimum coins for amount `i`. Initialize `dp[1..amount] = amount+1` sentinel and relax `dp[i] = min(dp[i], dp[i-c]+1)`.",
			Hints:          []string{"Use `amount + 1` as an unreachable sentinel value."},
			TestCases:      []models.TestCase{{Name: "Coin change cases", ExpectedOutput: "3\n-1\n0"}},
		},
		{
			Slug:       "challenge-go-product-except-self",
			Category:   models.CategoryCodingChallenge,
			Title:      "Product of Array Except Self Without Division (Go)",
			Difficulty: "medium",
			Language:   "go",
			Tags:       []string{"arrays", "prefix-sum", "go"},
			Summary:    "Compute product of all other elements in O(n) without using `/`.",
			Prompt:     "Implement `productExceptSelf(nums []int) []int` in O(n) time without division.",
			StarterCode: `package main

import "fmt"

func productExceptSelf(nums []int) []int {
	// TODO: prefix + suffix pass without division
	return nil
}

func main() {
	fmt.Println(productExceptSelf([]int{1, 2, 3, 4}))
	fmt.Println(productExceptSelf([]int{-1, 1, 0, -3, 3}))
}`,
			SolutionCode: `package main

import "fmt"

func productExceptSelf(nums []int) []int {
	n := len(nums)
	out := make([]int, n)
	prefix := 1
	for i := 0; i < n; i++ {
		out[i] = prefix
		prefix *= nums[i]
	}
	suffix := 1
	for i := n - 1; i >= 0; i-- {
		out[i] *= suffix
		suffix *= nums[i]
	}
	return out
}

func main() {
	fmt.Println(productExceptSelf([]int{1, 2, 3, 4}))
	fmt.Println(productExceptSelf([]int{-1, 1, 0, -3, 3}))
}`,
			ExpectedOutput: "[24 12 8 6]\n[0 0 9 0 0]",
			Explanation:    "First pass stores prefix product left of `i`; second pass multiplies running suffix product right of `i`.",
			Hints:          []string{"Do a left-to-right prefix pass followed by a right-to-left suffix pass."},
			TestCases:      []models.TestCase{{Name: "Zero and positive arrays", ExpectedOutput: "[24 12 8 6]\n[0 0 9 0 0]"}},
		},
		{
			Slug:       "challenge-go-detect-cycle-directed-graph",
			Category:   models.CategoryCodingChallenge,
			Title:      "Detect Cycle in Dependency Graph / Course Schedule (Go)",
			Difficulty: "hard",
			Language:   "go",
			Tags:       []string{"graphs", "topological-sort", "go"},
			Summary:    "Verify whether a directed prerequisite graph is a DAG (no circular dependencies).",
			Prompt:     "Implement `canFinish(n int, edges [][2]int) bool` returning `true` if all `n` tasks `[task, prereq]` can complete without a cycle.",
			StarterCode: `package main

import "fmt"

func canFinish(n int, edges [][2]int) bool {
	// TODO: Kahn's BFS topological sort
	return false
}

func main() {
	fmt.Println(canFinish(4, [][2]int{{1, 0}, {2, 1}, {3, 2}}))
	fmt.Println(canFinish(2, [][2]int{{1, 0}, {0, 1}}))
}`,
			SolutionCode: `package main

import "fmt"

func canFinish(n int, edges [][2]int) bool {
	adj := make([][]int, n)
	indeg := make([]int, n)
	for _, e := range edges {
		adj[e[1]] = append(adj[e[1]], e[0])
		indeg[e[0]]++
	}
	var q []int
	for i := 0; i < n; i++ {
		if indeg[i] == 0 {
			q = append(q, i)
		}
	}
	visited := 0
	for len(q) > 0 {
		u := q[0]
		q = q[1:]
		visited++
		for _, v := range adj[u] {
			indeg[v]--
			if indeg[v] == 0 {
				q = append(q, v)
			}
		}
	}
	return visited == n
}

func main() {
	fmt.Println(canFinish(4, [][2]int{{1, 0}, {2, 1}, {3, 2}}))
	fmt.Println(canFinish(2, [][2]int{{1, 0}, {0, 1}}))
}`,
			ExpectedOutput: "true\nfalse",
			Explanation:    "Kahn's algorithm tracks in-degrees; if every node reaches in-degree 0 (`visited == n`), there is no cycle.",
			Hints:          []string{"Use in-degree array + BFS queue starting from nodes with in-degree 0."},
			TestCases:      []models.TestCase{{Name: "Acyclic vs cyclic graph", ExpectedOutput: "true\nfalse"}},
		},
		{
			Slug:       "challenge-go-kth-largest-minheap",
			Category:   models.CategoryCodingChallenge,
			Title:      "Kth Largest Element Using `container/heap` (Go)",
			Difficulty: "medium",
			Language:   "go",
			Tags:       []string{"heap", "stdlib", "go"},
			Summary:    "Maintain a size-K min-heap in O(n log k) time.",
			Prompt:     "Implement `kthLargest(nums []int, k int) int` using Go's `container/heap` min-heap of size `k`.",
			StarterCode: `package main

import (
	"container/heap"
	"fmt"
)

type minHeap []int
func (h minHeap) Len() int           { return len(h) }
func (h minHeap) Less(i, j int) bool { return h[i] < h[j] }
func (h minHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *minHeap) Push(x any)        { *h = append(*h, x.(int)) }
func (h *minHeap) Pop() any          { old := *h; n := len(old); v := old[n-1]; *h = old[:n-1]; return v }

func kthLargest(nums []int, k int) int {
	_ = heap.Init
	// TODO: keep a min-heap of size k
	return 0
}

func main() {
	fmt.Println(kthLargest([]int{3, 2, 1, 5, 6, 4}, 2))
	fmt.Println(kthLargest([]int{3, 2, 3, 1, 2, 4, 5, 5, 6}, 4))
}`,
			SolutionCode: `package main

import (
	"container/heap"
	"fmt"
)

type minHeap []int
func (h minHeap) Len() int           { return len(h) }
func (h minHeap) Less(i, j int) bool { return h[i] < h[j] }
func (h minHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *minHeap) Push(x any)        { *h = append(*h, x.(int)) }
func (h *minHeap) Pop() any          { old := *h; n := len(old); v := old[n-1]; *h = old[:n-1]; return v }

func kthLargest(nums []int, k int) int {
	h := &minHeap{}
	heap.Init(h)
	for _, n := range nums {
		heap.Push(h, n)
		if h.Len() > k {
			heap.Pop(h)
		}
	}
	return (*h)[0]
}

func main() {
	fmt.Println(kthLargest([]int{3, 2, 1, 5, 6, 4}, 2))
	fmt.Println(kthLargest([]int{3, 2, 3, 1, 2, 4, 5, 5, 6}, 4))
}`,
			ExpectedOutput: "5\n4",
			Explanation:    "Keeping a min-heap of size `k` discards smaller elements via `heap.Pop`, leaving the kth largest at `(*h)[0]`.",
			Hints:          []string{"Pop whenever `h.Len() > k`."},
			TestCases:      []models.TestCase{{Name: "Min-heap kth largest", ExpectedOutput: "5\n4"}},
		},
		{
			Slug:       "challenge-php-palindrome-alnum",
			Category:   models.CategoryCodingChallenge,
			Title:      "Valid Alphanumeric Palindrome (PHP)",
			Difficulty: "easy",
			Language:   "php",
			Tags:       []string{"strings", "two-pointers", "php"},
			Summary:    "Check palindrome ignoring case and non-alphanumeric punctuation.",
			Prompt:     "Implement `isPalindrome(string $s): bool` ignoring spaces, punctuation, and letter casing.",
			StarterCode: `<?php
function isPalindrome(string $s): bool {
    // TODO: normalize alphanumeric chars and check two pointers
    return false;
}

echo (isPalindrome("A man, a plan, a canal: Panama") ? "true" : "false") . "\n";
echo (isPalindrome("race a car") ? "true" : "false") . "\n";`,
			SolutionCode: `<?php
function isPalindrome(string $s): bool {
    $clean = strtolower(preg_replace('/[^a-zA-Z0-9]/', '', $s));
    return $clean === strrev($clean);
}

echo (isPalindrome("A man, a plan, a canal: Panama") ? "true" : "false") . "\n";
echo (isPalindrome("race a car") ? "true" : "false") . "\n";`,
			ExpectedOutput: "true\nfalse",
			Explanation:    "Strip non-alphanumeric characters with `preg_replace`, lowercase, and compare against `strrev($clean)`.",
			Hints:          []string{"Use `/[^a-zA-Z0-9]/` or two pointers with `ctype_alnum`."},
			TestCases:      []models.TestCase{{Name: "Alphanumeric palindrome checks", ExpectedOutput: "true\nfalse"}},
		},
		{
			Slug:       "challenge-php-flatten-nested-array",
			Category:   models.CategoryCodingChallenge,
			Title:      "Recursively Flatten Arbitrary Nested Array (PHP)",
			Difficulty: "easy",
			Language:   "php",
			Tags:       []string{"arrays", "recursion", "php"},
			Summary:    "Flatten arbitrarily nested arrays into a single flat list while preserving order.",
			Prompt:     "Implement `flattenArray(array $items): array` without using `array_walk_recursive` tricks that lose empty arrays.",
			StarterCode: `<?php
function flattenArray(array $items): array {
    // TODO
    return [];
}

echo json_encode(flattenArray([1, [2, [3, 4], 5], [], [6]])) . "\n";`,
			SolutionCode: `<?php
function flattenArray(array $items): array {
    $out = [];
    foreach ($items as $item) {
        if (is_array($item)) {
            array_push($out, ...flattenArray($item));
        } else {
            $out[] = $item;
        }
    }
    return $out;
}

echo json_encode(flattenArray([1, [2, [3, 4], 5], [], [6]])) . "\n";`,
			ExpectedOutput: "[1,2,3,4,5,6]",
			Explanation:    "Recurse whenever `is_array($item)` and spread the flattened sub-result into `$out`.",
			Hints:          []string{"Check `is_array($item)` and spread results with `...`."},
			TestCases:      []models.TestCase{{Name: "Nested array flattening", ExpectedOutput: "[1,2,3,4,5,6]"}},
		},
		{
			Slug:       "challenge-php-run-length-encoding",
			Category:   models.CategoryCodingChallenge,
			Title:      "Run-Length String Compression (PHP)",
			Difficulty: "easy",
			Language:   "php",
			Tags:       []string{"strings", "encoding", "php"},
			Summary:    "Compress consecutive repeated characters into `<char><count>` runs.",
			Prompt:     "Implement `compressRLE(string $s): string` turning `'aaabbcdddd'` into `'a3b2c1d4'`.",
			StarterCode: `<?php
function compressRLE(string $s): string {
    // TODO
    return '';
}

echo compressRLE('aaabbcdddd') . "\n";
echo compressRLE('') . "\n";
echo compressRLE('x') . "\n";`,
			SolutionCode: `<?php
function compressRLE(string $s): string {
    if ($s === '') return '';
    $out = '';
    $len = strlen($s);
    $count = 1;
    for ($i = 1; $i <= $len; $i++) {
        if ($i < $len && $s[$i] === $s[$i - 1]) {
            $count++;
        } else {
            $out .= $s[$i - 1] . $count;
            $count = 1;
        }
    }
    return $out;
}

echo compressRLE('aaabbcdddd') . "\n";
echo compressRLE('') . "\n";
echo compressRLE('x') . "\n";`,
			ExpectedOutput: "a3b2c1d4\n\nx1",
			Explanation:    "Loop up to `$len` inclusive so the final run flushes cleanly at `$i === $len`.",
			Hints:          []string{"Handle empty string first and flush the last run at `$i === $len`."},
			TestCases:      []models.TestCase{{Name: "RLE string encoding", ExpectedOutput: "a3b2c1d4\n\nx1"}},
		},
		{
			Slug:       "challenge-php-first-non-repeating-char",
			Category:   models.CategoryCodingChallenge,
			Title:      "First Non-Repeating Character Index (PHP)",
			Difficulty: "easy",
			Language:   "php",
			Tags:       []string{"strings", "hashing", "php"},
			Summary:    "Find the 0-based index of the first character appearing exactly once.",
			Prompt:     "Implement `firstUniqueChar(string $s): int` returning `-1` if all characters repeat.",
			StarterCode: `<?php
function firstUniqueChar(string $s): int {
    // TODO
    return -1;
}

echo firstUniqueChar('Dnyansons') . "\n";
echo firstUniqueChar('aabbcc') . "\n";
echo firstUniqueChar('swiss') . "\n";`,
			SolutionCode: `<?php
function firstUniqueChar(string $s): int {
    $counts = [];
    $len = strlen($s);
    for ($i = 0; $i < $len; $i++) {
        $ch = $s[$i];
        $counts[$ch] = ($counts[$ch] ?? 0) + 1;
    }
    for ($i = 0; $i < $len; $i++) {
        if ($counts[$s[$i]] === 1) {
            return $i;
        }
    }
    return -1;
}

echo firstUniqueChar('Dnyansons') . "\n";
echo firstUniqueChar('aabbcc') . "\n";
echo firstUniqueChar('swiss') . "\n";`,
			ExpectedOutput: "0\n-1\n1",
			Explanation:    "Two O(n) passes: first count character frequencies, then return the first index with count `1`.",
			Hints:          []string{"Count occurrences in pass 1, locate first count === 1 in pass 2."},
			TestCases:      []models.TestCase{{Name: "Unique character indices", ExpectedOutput: "0\n-1\n1"}},
		},
		{
			Slug:       "challenge-php-deep-array-merge",
			Category:   models.CategoryCodingChallenge,
			Title:      "Deep Config Array Merge With Override Semantics (PHP)",
			Difficulty: "medium",
			Language:   "php",
			Tags:       []string{"arrays", "recursion", "php"},
			Summary:    "Merge associative nested config arrays without turning scalar overrides into arrays (unlike `array_merge_recursive`).",
			Prompt:     "Implement `deepMerge(array $base, array $override): array` so nested associative keys merge recursively while scalar/list keys overwrite.",
			StarterCode: `<?php
function deepMerge(array $base, array $override): array {
    // TODO
    return [];
}

$a = ['db' => ['host' => '127.0.0.1', 'port' => 3306], 'tags' => ['v1']];
$b = ['db' => ['port' => 3307], 'tags' => ['v2']];
echo json_encode(deepMerge($a, $b)) . "\n";`,
			SolutionCode: `<?php
function isAssoc(array $arr): bool {
    if ($arr === []) return false;
    return array_keys($arr) !== range(0, count($arr) - 1);
}

function deepMerge(array $base, array $override): array {
    foreach ($override as $k => $v) {
        if (isset($base[$k]) && is_array($base[$k]) && is_array($v) && isAssoc($base[$k]) && isAssoc($v)) {
            $base[$k] = deepMerge($base[$k], $v);
        } else {
            $base[$k] = $v;
        }
    }
    return $base;
}

$a = ['db' => ['host' => '127.0.0.1', 'port' => 3306], 'tags' => ['v1']];
$b = ['db' => ['port' => 3307], 'tags' => ['v2']];
echo json_encode(deepMerge($a, $b)) . "\n";`,
			ExpectedOutput: `{"db":{"host":"127.0.0.1","port":3307},"tags":["v2"]}`,
			Explanation:    "PHP's `array_merge_recursive` turns duplicate scalar keys into arrays! Checking `isAssoc` lets associative sub-maps merge while replacing lists and scalars cleanly.",
			Hints:          []string{"Distinguish associative maps from indexed lists before recursing."},
			TestCases:      []models.TestCase{{Name: "Config deep merge", ExpectedOutput: `{"db":{"host":"127.0.0.1","port":3307},"tags":["v2"]}`}},
		},
		{
			Slug:       "challenge-node-debounce-utility",
			Category:   models.CategoryCodingChallenge,
			Title:      "Implement `debounce(fn, waitMs)` in JavaScript (Node.js)",
			Difficulty: "medium",
			Language:   "nodejs",
			Tags:       []string{"closures", "timers", "nodejs"},
			Summary:    "Delay invoking `fn` until `waitMs` milliseconds have elapsed after the last call.",
			Prompt:     "Implement `debounce(fn, wait)` preserving arguments and cancelling pending timers on rapid calls.",
			StarterCode: `function debounce(fn, wait) {
  // TODO: return debounced wrapper
  return fn;
}

const calls = [];
const log = debounce((x) => calls.push(x), 40);
log('a');
log('ab');
log('abc');
setTimeout(() => console.log(calls.join(',')), 90);`,
			SolutionCode: `function debounce(fn, wait) {
  let timer = null;
  return function (...args) {
    clearTimeout(timer);
    timer = setTimeout(() => fn.apply(this, args), wait);
  };
}

const calls = [];
const log = debounce((x) => calls.push(x), 40);
log('a');
log('ab');
log('abc');
setTimeout(() => console.log(calls.join(',')), 90);`,
			ExpectedOutput: "abc",
			Explanation:    "Close over `timer`; on each call invoke `clearTimeout(timer)` and schedule a new `setTimeout` forwarding `this` and `args`.",
			Hints:          []string{"Keep `let timer = null` inside `debounce` closure."},
			TestCases:      []models.TestCase{{Name: "Debounce rapid burst", ExpectedOutput: "abc"}},
		},
		{
			Slug:       "challenge-node-deep-clone",
			Category:   models.CategoryCodingChallenge,
			Title:      "Deep Clone Objects & Arrays Handling Circular References (Node.js)",
			Difficulty: "hard",
			Language:   "nodejs",
			Tags:       []string{"recursion", "weakmap", "nodejs"},
			Summary:    "Implement `deepClone(val)` handling nested arrays, objects, Dates, and cyclic references using `WeakMap`.",
			Prompt:     "Implement `deepClone(value, seen = new WeakMap())` without `JSON.parse(JSON.stringify(...))` so circular references do not stack-overflow.",
			StarterCode: `function deepClone(val, seen = new WeakMap()) {
  // TODO: handle primitives, Date, Array, Object, and WeakMap cycle guard
  return val;
}

const obj = { a: 1, nested: [2, 3] };
obj.self = obj;
const copy = deepClone(obj);
copy.nested.push(99);
console.log(obj.nested.length, copy.nested.length, copy.self === copy, copy !== obj);`,
			SolutionCode: `function deepClone(val, seen = new WeakMap()) {
  if (val === null || typeof val !== 'object') return val;
  if (val instanceof Date) return new Date(val.getTime());
  if (seen.has(val)) return seen.get(val);
  const out = Array.isArray(val) ? [] : {};
  seen.set(val, out);
  for (const key of Object.keys(val)) {
    out[key] = deepClone(val[key], seen);
  }
  return out;
}

const obj = { a: 1, nested: [2, 3] };
obj.self = obj;
const copy = deepClone(obj);
copy.nested.push(99);
console.log(obj.nested.length, copy.nested.length, copy.self === copy, copy !== obj);`,
			ExpectedOutput: "2 3 true true",
			Explanation:    "Storing `seen.set(val, out)` *before* recursing into properties breaks cycles cleanly and maps `copy.self` back to `copy`.",
			Hints:          []string{"Register `seen.set(val, out)` prior to cloning child keys."},
			TestCases:      []models.TestCase{{Name: "Deep clone with self-cycle", ExpectedOutput: "2 3 true true"}},
		},
		{
			Slug:       "challenge-node-promise-all-polyfill",
			Category:   models.CategoryCodingChallenge,
			Title:      "Implement `promiseAll(iterable)` From Scratch (Node.js)",
			Difficulty: "medium",
			Language:   "nodejs",
			Tags:       []string{"promises", "async", "nodejs"},
			Summary:    "Preserve result order regardless of completion order and reject immediately on first failure.",
			Prompt:     "Implement `promiseAll(items)` handling both Promises and plain values, empty arrays, and fail-fast rejections.",
			StarterCode: `function promiseAll(items) {
  // TODO
  return Promise.resolve([]);
}

(async () => {
  const slow = new Promise((r) => setTimeout(() => r('first'), 30));
  const fast = Promise.resolve('second');
  console.log((await promiseAll([slow, fast, 3])).join('|'));
  console.log((await promiseAll([])).length);
  try {
    await promiseAll([Promise.resolve(1), Promise.reject(new Error('boom'))]);
  } catch (e) {
    console.log(e.message);
  }
})();`,
			SolutionCode: `function promiseAll(items) {
  return new Promise((resolve, reject) => {
    const arr = Array.from(items);
    if (arr.length === 0) return resolve([]);
    const out = new Array(arr.length);
    let done = 0;
    arr.forEach((p, idx) => {
      Promise.resolve(p).then((val) => {
        out[idx] = val;
        if (++done === arr.length) resolve(out);
      }, reject);
    });
  });
}

(async () => {
  const slow = new Promise((r) => setTimeout(() => r('first'), 30));
  const fast = Promise.resolve('second');
  console.log((await promiseAll([slow, fast, 3])).join('|'));
  console.log((await promiseAll([])).length);
  try {
    await promiseAll([Promise.resolve(1), Promise.reject(new Error('boom'))]);
  } catch (e) {
    console.log(e.message);
  }
})();`,
			ExpectedOutput: "first|second|3\n0\nboom",
			Explanation:    "Assign `out[idx] = val` by original index (never `.push()`) and resolve only when `done === arr.length`.",
			Hints:          []string{"Handle `arr.length === 0` immediately and store results at `out[idx]`."},
			TestCases:      []models.TestCase{{Name: "Order preservation & rejection", ExpectedOutput: "first|second|3\n0\nboom"}},
		},
		{
			Slug:       "challenge-node-async-concurrency-pool",
			Category:   models.CategoryCodingChallenge,
			Title:      "Bounded Async Worker Pool (`pLimit` / `mapLimit` in Node.js)",
			Difficulty: "hard",
			Language:   "nodejs",
			Tags:       []string{"concurrency", "promises", "nodejs"},
			Summary:    "Execute N async tasks with at most `limit` running concurrently while preserving output order.",
			Prompt:     "Implement `mapLimit(items, limit, fn)` so at most `limit` promises run simultaneously and the resolved array preserves input order.",
			StarterCode: `async function mapLimit(items, limit, fn) {
  // TODO
  return [];
}

(async () => {
  let active = 0, peak = 0;
  const res = await mapLimit([10, 20, 30, 40, 50], 2, async (x) => {
    active++;
    peak = Math.max(peak, active);
    await new Promise((r) => setTimeout(r, 15));
    active--;
    return x * 2;
  });
  console.log(res.join(','), peak <= 2);
})();`,
			SolutionCode: `async function mapLimit(items, limit, fn) {
  const results = new Array(items.length);
  let nextIdx = 0;
  async function worker() {
    while (nextIdx < items.length) {
      const idx = nextIdx++;
      results[idx] = await fn(items[idx], idx);
    }
  }
  const workers = Array.from({ length: Math.min(limit, items.length) }, worker);
  await Promise.all(workers);
  return results;
}

(async () => {
  let active = 0, peak = 0;
  const res = await mapLimit([10, 20, 30, 40, 50], 2, async (x) => {
    active++;
    peak = Math.max(peak, active);
    await new Promise((r) => setTimeout(r, 15));
    active--;
    return x * 2;
  });
  console.log(res.join(','), peak <= 2);
})();`,
			ExpectedOutput: "20,40,60,80,100 true",
			Explanation:    "Spawn `min(limit, items.length)` async worker loops pulling the next index `idx = nextIdx++` synchronously before `await`.",
			Hints:          []string{"Increment `nextIdx++` synchronously before `await fn(...)`."},
			TestCases:      []models.TestCase{{Name: "Bounded worker pool", ExpectedOutput: "20,40,60,80,100 true"}},
		},
		{
			Slug:       "challenge-node-event-emitter-mini",
			Category:   models.CategoryCodingChallenge,
			Title:      "Build a Lightweight `MiniEmitter` (`on`, `once`, `off`, `emit`) in Node.js",
			Difficulty: "medium",
			Language:   "nodejs",
			Tags:       []string{"events", "oop", "nodejs"},
			Summary:    "Implement a pub/sub EventEmitter supporting one-time `once` listeners and removal via `off`.",
			Prompt:     "Complete `MiniEmitter` with `on`, `once`, `off`, and `emit`.",
			StarterCode: `class MiniEmitter {
  constructor() { this.map = new Map(); }
  on(evt, fn) {}
  once(evt, fn) {}
  off(evt, fn) {}
  emit(evt, ...args) {}
}

const ee = new MiniEmitter();
const out = [];
const inc = (v) => out.push('on:' + v);
ee.on('msg', inc);
ee.once('msg', (v) => out.push('once:' + v));
ee.emit('msg', 1);
ee.emit('msg', 2);
ee.off('msg', inc);
ee.emit('msg', 3);
console.log(out.join('|'));`,
			SolutionCode: `class MiniEmitter {
  constructor() { this.map = new Map(); }
  on(evt, fn) {
    if (!this.map.has(evt)) this.map.set(evt, []);
    this.map.get(evt).push(fn);
    return this;
  }
  once(evt, fn) {
    const wrapper = (...args) => {
      this.off(evt, wrapper);
      fn(...args);
    };
    wrapper._orig = fn;
    return this.on(evt, wrapper);
  }
  off(evt, fn) {
    const list = this.map.get(evt) || [];
    this.map.set(evt, list.filter((f) => f !== fn && f._orig !== fn));
    return this;
  }
  emit(evt, ...args) {
    const list = [...(this.map.get(evt) || [])];
    for (const fn of list) fn(...args);
  }
}

const ee = new MiniEmitter();
const out = [];
const inc = (v) => out.push('on:' + v);
ee.on('msg', inc);
ee.once('msg', (v) => out.push('once:' + v));
ee.emit('msg', 1);
ee.emit('msg', 2);
ee.off('msg', inc);
ee.emit('msg', 3);
console.log(out.join('|'));`,
			ExpectedOutput: "on:1|once:1|on:2",
			Explanation:    "Snapshot `[...(this.map.get(evt) || [])]` during `emit` so `once` calling `off` mid-loop never skips the next listener!",
			Hints:          []string{"Iterate over a shallow copy of listeners in `emit`."},
			TestCases:      []models.TestCase{{Name: "EventEmitter on/once/off", ExpectedOutput: "on:1|once:1|on:2"}},
		},
		{
			Slug:       "challenge-node-two-pointer-sorted-dedupe",
			Category:   models.CategoryCodingChallenge,
			Title:      "In-Place Sorted Array Deduplication (Node.js)",
			Difficulty: "easy",
			Language:   "nodejs",
			Tags:       []string{"arrays", "two-pointers", "nodejs"},
			Summary:    "Remove duplicates in-place from a sorted array and return the new logical length.",
			Prompt:     "Implement `removeDuplicates(nums)` in O(n) time and O(1) space returning the unique prefix count.",
			StarterCode: `function removeDuplicates(nums) {
  // TODO: two pointers
  return 0;
}

const a = [0, 0, 1, 1, 1, 2, 2, 3, 3, 4];
const k = removeDuplicates(a);
console.log(k, a.slice(0, k).join(','));`,
			SolutionCode: `function removeDuplicates(nums) {
  if (nums.length === 0) return 0;
  let w = 1;
  for (let r = 1; r < nums.length; r++) {
    if (nums[r] !== nums[w - 1]) {
      nums[w++] = nums[r];
    }
  }
  return w;
}

const a = [0, 0, 1, 1, 1, 2, 2, 3, 3, 4];
const k = removeDuplicates(a);
console.log(k, a.slice(0, k).join(','));`,
			ExpectedOutput: "5 0,1,2,3,4",
			Explanation:    "Maintain slow write pointer `w` and advance whenever `nums[r] !== nums[w - 1]`.",
			Hints:          []string{"Start write pointer `w = 1` and compare `nums[r]` to `nums[w - 1]`."},
			TestCases:      []models.TestCase{{Name: "In-place deduplication", ExpectedOutput: "5 0,1,2,3,4"}},
		},
	}
}
