package part1

import (
	"os"
	"fmt"
	"strings"
)

func Run(){
	file, err := os.ReadFile("part-1/input.txt")
	if err != nil{
		fmt.Println(err)
	}

	total := 0
	banks := strings.Split(string(file), "\r\n")

	for _, bank := range banks{
		best_left, best_right := 0,0

		for i, n := range bank{
			num := int(n - '0')
			
			flag_used_best_l := false
			if i < len(bank)-1{
				if num > best_left{
					best_left = num
					best_right = 0
					flag_used_best_l = true
				}
			}

			if !flag_used_best_l && num > best_right{
				best_right = num
			}
		}

		total += best_left*10 + best_right
	}

	fmt.Println(total)

}