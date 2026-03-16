package Air

import (
	"context"
	"fmt"
	"sync"
	"time"
)

func davact(ctx context.Context, wg *sync.WaitGroup, transferpoint chan<- int, davb int, n int) {
	defer wg.Done()
	for {
		select {
		case <-ctx.Done():
			fmt.Println("Я датчик давления номер:", n, "Закончил свою работу")
			return
		default:
			fmt.Println("Я датчик давления номер:", n, "Начал собирать данные о давлении")
			time.Sleep(1 * time.Second)
			fmt.Println("Я датчик номер:", n, "Собрал данные о давлении, оно равно:", davb)
			transferpoint <- davb
			fmt.Println("Я датчик номер:", n, "Передал информацию на станцию о давлении в", davb, "баллов")
		}
	}
}
func DavacttPool(ctx context.Context, davactCount int) <-chan int {
	davbTransferPoint := make(chan int)
	wg := &sync.WaitGroup{}
	for i := 1; i <= davactCount; i++ {
		wg.Add(1)
		go davact(ctx, wg, davbTransferPoint, i*3, i)
	}
	go func() {
		wg.Wait()
		close(davbTransferPoint)
	}()
	return davbTransferPoint
}
