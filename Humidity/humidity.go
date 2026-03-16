package Humidity

import (
	"context"
	"fmt"
	"sync"
	"time"
)

func humiditygr(ctx context.Context, wg *sync.WaitGroup, transferpoint chan<- int, humb int, n int) {
	defer wg.Done()
	for {
		select {
		case <-ctx.Done():
			fmt.Println("Я датчик влажности номер:", n, "Закончил свою работу")
			return
		default:
			fmt.Println("Я датчик влажности номер:", n, "Начал собирать данные о влажности")
			time.Sleep(1 * time.Second)
			fmt.Println("Я датчик номер:", n, "Собрал данные влажности,влажность равна:", humb)
			transferpoint <- humb
			fmt.Println("Я датчик номер:", n, "Передал информацию на станцию о влажности в", humb, "градусов")
		}
	}
}
func HumgrPool(ctx context.Context, humgrCount int) <-chan int {
	humbTransferPoint := make(chan int)
	wg := &sync.WaitGroup{}
	for i := 1; i <= humgrCount; i++ {
		wg.Add(1)
		go humiditygr(ctx, wg, humbTransferPoint, i+2, i)
	}
	go func() {
		wg.Wait()
		close(humbTransferPoint)
	}()
	return humbTransferPoint
}
