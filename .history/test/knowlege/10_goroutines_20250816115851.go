package knowlege

import (
	"fmt"
	"sync"
	"time"
)

// printNumbers: 并发打印函数，带睡眠模拟工作
func printNumbers(id int) {
	for i := 0; i < 3; i++ {
		fmt.Printf("Goroutine %d: %d\n", id, i)
		time.Sleep(50 * time.Millisecond)
	}
}

// F10: 演示 goroutine、channel、WaitGroup、Mutex
func F10() {
	// WaitGroup 等待所有 goroutine 完成
	var wg sync.WaitGroup

	// 启动多个 goroutine
	for i := 0; i < 3; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			printNumbers(id)
		}(i)
	}
	// 等待 goroutine 完成
	wg.Wait()
	fmt.Println("所有 goroutine 已完成")

	// Channel 通信示例
	ch := make(chan int)
	go func() {
		// 生产者：发送 3 个值后关闭通道
		for i := 0; i < 3; i++ {
			ch <- i
		}
		close(ch)
	}()
	// 消费者：从通道读取直到关闭
	for v := range ch {
		fmt.Println("接收到:", v)
	}

	// 并发安全的共享数据操作示例（Map 保护）
	var mu sync.Mutex
	counter := 0
	var wg2 sync.WaitGroup
	for i := 0; i < 5; i++ {
		wg2.Add(1)
		go func() {
			defer wg2.Done()
			// 在修改共享 counter 前加锁
			mu.Lock()
			counter++
			mu.Unlock()
		}()
	}
	wg2.Wait()
	fmt.Println("并发安全计数结果:", counter)
}
