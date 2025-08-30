package main

import (
	"fmt"
	"sync"
)

func main() {
	nums := []int{2, 4, 6, 8, 10}

	var wg sync.WaitGroup

	wg.Add(len(nums))

	for _, n := range nums {
		n := n //  фиксируем значение для кажой горутины
		go func() {
			defer wg.Done()
			sq := n * n
			fmt.Println(sq)
		}()
	}
	wg.Wait()
}
