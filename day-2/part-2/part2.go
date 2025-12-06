package part2

import (
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
)

func Run() {
	file, err := os.ReadFile("part-2/input.txt")
	if err != nil {
		fmt.Println(err)
	}
	intervals := strings.Split(string(file), ",")

	total := 0

	for _, inter := range intervals {
		parts := strings.Split(inter, "-")
		left, err := strconv.Atoi(parts[0])
		if err != nil {
			fmt.Println(err)
		}
		right, err := strconv.Atoi(parts[1])
		if err != nil {
			fmt.Println(err)
		}

		// terribly inefficient solution, but good enough
		for i := left; i <= right; i++ {
			str_i := strconv.Itoa(i)
			for frac := 2; frac <= len(str_i); frac++ {
				if len(str_i)%frac != 0 {
					continue
				}

				mask := int(math.Pow10(len(str_i) / frac))

				local_i := i
				flag := false
				for local_i > 0 {
					if local_i%mask != i%mask {
						flag = true
						break
					}
					local_i /= mask
				}

				if !flag {
					total += i
					break
				}
			}
		}

	}

	fmt.Println(total)
}
