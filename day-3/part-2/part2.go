package part2

import (
	"fmt"
	"math"
	"os"
	"strings"
)

func best_k_string(cur_i int, k int, str string) int {
	best_left, best_right := 0, 0

	if k == 0 {
		return 0
	}

	for i := cur_i; i < len(str)-k+1; i++ {
		if i > len(str)-1 {
			break
		}
		num := int(str[i] - '0')
		if num > best_left {
			best_left = num
			best_right = best_k_string(i+1, k-1, str)
		}
	}

	return int(math.Pow10(k-1))*best_left + best_right
}

func Run() {
	file, err := os.ReadFile("part-2/input.txt")
	if err != nil {
		fmt.Println(err)
	}

	total := 0
	banks := strings.Split(string(file), "\r\n")

	for _, bank := range banks {
		total += best_k_string(0, 12, bank)
	}

	fmt.Println(total)
}
