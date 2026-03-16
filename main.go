package main

import (
	"context"
	Air "dat/Air"
	"dat/Humidity"
	"dat/Seismicactivity"
	"fmt"
	"sync"
	"time"
)

var airdav []int
var seisball []int
var hum []int

func main() {
	mtx := sync.Mutex{}
	seisContext, seisCancel := context.WithCancel(context.Background())
	humidityContext, humidityCancel := context.WithCancel(context.Background())
	airdavContext, airdavCancel := context.WithCancel(context.Background())
	seiTrPo := Seismicactivity.SeisactPool(seisContext, 10)
	HumTrPo := Humidity.HumgrPool(humidityContext, 15)
	AirTrPo := Air.DavacttPool(airdavContext, 20)
	go func() {
		time.Sleep(6 * time.Second)
		fmt.Println("Все датчики сейсмической активности закочнили свою работу")
		seisCancel()

	}()
	go func() {
		time.Sleep(9 * time.Second)
		fmt.Println("Все датчики влажности закочнили свою работу")
		humidityCancel()

	}()
	go func() {
		time.Sleep(12 * time.Second)
		fmt.Println("Все датчики давления закочнили свою работу")
		airdavCancel()

	}()
	initTime := time.Now()
	wg := &sync.WaitGroup{}
	go func() {

	}()
	wg.Add(1)
	go func() {
		defer wg.Done()
		for v := range AirTrPo {
			mtx.Lock()
			airdav = append(airdav, v)
			mtx.Unlock()
		}
	}()
	wg.Add(1)
	go func() {
		defer wg.Done()
		for v := range seiTrPo {
			mtx.Lock()
			seisball = append(seisball, v)
			mtx.Unlock()
		}
	}()
	wg.Add(1)
	go func() {
		defer wg.Done()
		for v := range HumTrPo {
			mtx.Lock()
			hum = append(hum, v)
			mtx.Unlock()
		}
	}()
	wg.Wait()
	mtx.Lock()
	fmt.Println("Всего получено измерений воздушного давления:", len(airdav))
	mtx.Unlock()
	mtx.Lock()
	fmt.Println("Всего получено измерений сейсмической активности: ", len(seisball))
	mtx.Unlock()
	mtx.Lock()
	fmt.Println("Всего получено измерений влажности: ", len(hum))
	mtx.Unlock()
	fmt.Println("Время выполнения задачи:", time.Since(initTime))

}
