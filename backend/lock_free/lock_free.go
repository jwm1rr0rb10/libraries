package main

import (
	"fmt"
	"runtime"
	"sync/atomic"
	"time"
	"unsafe"

	"github.com/shopspring/decimal"
)

// AddSpotKline
type AddSpotKline struct {
	Table            string
	ID               string
	Symbol           string
	Interval         string
	OpenTime         time.Time
	CloseTime        time.Time
	TypeTrend        bool
	Open             decimal.Decimal
	High             decimal.Decimal
	Low              decimal.Decimal
	Close            decimal.Decimal
	Volume           decimal.Decimal
	QuoteAssetVolume decimal.Decimal
}

// node для очереди
type node struct {
	value unsafe.Pointer // *AddSpotKline
	next  unsafe.Pointer // *node
}

// MPMCQueue – реализация очереди в стиле Vyukov с предвыгрузкой данных
type MPMCQueue struct {
	head unsafe.Pointer // *node
	tail unsafe.Pointer // *node
}

// prefetch – функция для предварительной загрузки данных в кэш.
// Реализация в ассемблерном файле prefetch_amd64.s
//
//go:noescape
func prefetch(addr unsafe.Pointer) {}

func NewMPMCQueue() *MPMCQueue {
	dummy := unsafe.Pointer(&node{})
	return &MPMCQueue{
		head: dummy,
		tail: dummy,
	}
}

// Enqueue добавляет элемент в очередь
func (q *MPMCQueue) Enqueue(value *AddSpotKline) {
	n := &node{value: unsafe.Pointer(value)}
	for {
		tail := atomic.LoadPointer(&q.tail)
		// Предвыгружаем tail.next для ускорения CAS
		prefetch(unsafe.Pointer(&((*node)(tail).next)))
		next := atomic.LoadPointer(&((*node)(tail).next))
		if next == nil {
			// Попытка вставить новый узел в tail.next
			if atomic.CompareAndSwapPointer(&((*node)(tail).next), nil, unsafe.Pointer(n)) {
				// Обновляем tail до нового узла
				atomic.CompareAndSwapPointer(&q.tail, tail, unsafe.Pointer(n))
				return
			}
		} else {
			// Помогаем продвинуть tail вперёд
			atomic.CompareAndSwapPointer(&q.tail, tail, next)
		}
		// Yield для уменьшения активного ожидания
		runtime.Gosched()
	}
}

// Dequeue удаляет элемент из очереди и возвращает его
func (q *MPMCQueue) Dequeue() *AddSpotKline {
	for {
		head := atomic.LoadPointer(&q.head)
		tail := atomic.LoadPointer(&q.tail)
		// Предвыгружаем head.next для ускорения CAS
		prefetch(unsafe.Pointer(&((*node)(head).next)))
		next := atomic.LoadPointer(&((*node)(head).next))
		if next == nil {
			// Очередь пуста
			return nil
		}
		if head == tail {
			// Если tail отстает, пытаемся его обновить
			atomic.CompareAndSwapPointer(&q.tail, tail, next)
		} else {
			// Попытка продвинуть head
			if atomic.CompareAndSwapPointer(&q.head, head, next) {
				// Возвращаем значение узла, освобождаем ссылку для GC
				item := (*AddSpotKline)(atomic.LoadPointer(&((*node)(next).value)))
				(*node)(head).next = nil
				return item
			}
		}
		// Yield, чтобы дать шанс другим потокам
		runtime.Gosched()
	}
}

// Пример использования очереди
func main() {
	queue := NewMPMCQueue()

	// Запуск нескольких горутин-производителей
	for i := 0; i < 4; i++ {
		go func(id int) {
			for j := 0; j < 250; j++ {
				kline := &AddSpotKline{
					Symbol:   fmt.Sprintf("BTC/USDT"),
					Interval: fmt.Sprintf("%dmin", j%60),
				}
				queue.Enqueue(kline)
			}
		}(i)
	}

	// Запуск нескольких горутин-потребителей
	done := make(chan struct{})
	for i := 0; i < 4; i++ {
		go func(id int) {
			count := 0
			for count < 250 {
				item := queue.Dequeue()
				if item != nil {
					// Обработка элемента
					fmt.Printf("[Consumer %d] %s - %s\n", id, item.Symbol, item.Interval)
					count++
				} else {
					// Если очередь пуста, подождем немного
					time.Sleep(10 * time.Microsecond)
				}
			}
			done <- struct{}{}
		}(i)
	}

	// Ждем завершения обработки
	for i := 0; i < 4; i++ {
		<-done
	}
}
