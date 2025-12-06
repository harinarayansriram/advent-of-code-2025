package part2

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func timesPointToZero(current int, delta int) int {
	count := delta / 100
	if count < 0 {
		count *= -1
	}
	delta %= 100

	// assert current is nonnegative
	if current < 0 {
		fmt.Println("Something went wrong")
	}

	if current != 0 && (delta+current >= 100 || delta+current <= 0) {
		count++
	}

	return count
}

func Run() {
	data, err := os.ReadFile("part-2/input.txt")
	if err != nil {
		fmt.Println(err)
	}
	rows := strings.Split(string(data), "\r\n")

	current := 50

	count := 0

	for _, row := range rows {
		sgn := 1
		if row[0] == 'L' {
			sgn = -1
		}
		clicks, err := strconv.Atoi(row[1:])
		if err != nil {
			fmt.Println(err)
		}

		delta := sgn * clicks
		count += timesPointToZero(current, delta)
		current += delta
		current %= 100
		if current < 0 {
			current += 100
		}
	}

	fmt.Println(count)
}
