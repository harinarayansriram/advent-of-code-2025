package part1

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func Run(){
	data, err := os.ReadFile("part-1/input.txt")
	if err != nil {
		fmt.Println(err)
	}
	rows := strings.Split(string(data), "\r\n")

	current := 50

	count := 0

	for _, row := range rows{
		sgn := 1
		if row[0] == 'L'{
			sgn = -1
		}
		clicks, err := strconv.Atoi(row[1:])
		if err != nil {
			fmt.Println(err)
		}
		current += sgn * clicks

		if(current < 0){
			current += 100
		}

		current %= 100

		if current == 0 {
			count++
		}
	}

	fmt.Println(count)
}