package knowlege

import (
	"fmt"
	"sync"
	"time"
)

// 并发打印函数
func printNumbers(id int) {
	for i := 0; i < 5; i++ {
		time.Sleep(time.Millisecond * 100)
		fmt.Printf("Goroutine %d: %d\n", id, i)
	}
}

func F10() {
	// 使用 WaitGroup 等待所有 goroutine 完成
	var wg sync.WaitGroup

	// 创建多个 goroutine
	for i := 0; i < 3; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			printNumbers(id)
		}(i)
	}

	// 等待所有 goroutine 完成
	wg.Wait()
	fmt.Println("所有 goroutine 已完成")

	// 使用通道进行 goroutine 通信
	ch := make(chan int)

	go func() {
		for i := 0; i < 5; i++ {
			ch <- i
			time.Sleep(time.Millisecond * 500)
		}
		close(ch)
	}()

	// 从通道接收数据
	for num := range ch {
		fmt.Println("接收到:", num)
	}
}
