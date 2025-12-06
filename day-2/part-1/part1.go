package part1

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func Run() {
	file, err := os.ReadFile("part-1/input.txt")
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
			if len(str_i)%2 == 0 {
				half_len := len(str_i) / 2
				if str_i[:half_len] == str_i[half_len:] {
					total += i
				}
			}
		}

	}

	fmt.Println(total)
}
