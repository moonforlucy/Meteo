package Seismicactivity

import (
	"context"
	"fmt"
	"sync"
	"time"
)

func seisact(ctx context.Context, wg *sync.WaitGroup, transferpoint chan<- int, zemb int, n int) {
	defer wg.Done()
	for {
		select {
		case <-ctx.Done():
			fmt.Println("Я датчик сейсмической активности номер:", n, "Закончил свою работу")
			return
		default:
			fmt.Println("Я датчик сейсмической активности номер:", n, "Начал собирать данные о землятресениях")
			time.Sleep(1 * time.Second)
			fmt.Println("Я датчик номер:", n, "Собрал данные о землятресениях,магнитуда равна:", zemb)
			transferpoint <- zemb
			fmt.Println("Я датчик номер:", n, "Передал информацию на станцию о магнитуде в", zemb, "баллов")
		}
	}
}
func SeisactPool(ctx context.Context, seisactCount int) <-chan int {
	zembTransferPoint := make(chan int)
	wg := &sync.WaitGroup{}
	for i := 1; i <= seisactCount; i++ {
		wg.Add(1)
		go seisact(ctx, wg, zembTransferPoint, i+1, i)
	}
	go func() {
		wg.Wait()
		close(zembTransferPoint)
	}()
	return zembTransferPoint
}
