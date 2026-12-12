package main

import "fmt"

// Strategy
type SortingStrategy interface {
	Sort(sl []int)
}

type BubbleSortStrategy struct{}

func (b BubbleSortStrategy) Sort(sl []int) {
	for end := len(sl) - 1; end > 0; end-- {
		for i := 0; i < end; i++ {
			if sl[i] > sl[i+1] {
				sl[i], sl[i+1] = sl[i+1], sl[i]
			}
		}
	}
}

type QuickSortStrategy struct{}

func (q QuickSortStrategy) Sort(sl []int) {
	if len(sl) < 2 {
		return
	}
	pivot := sl[len(sl)/2]
	l, r := 0, len(sl)-1
	for l <= r {
		for sl[l] < pivot {
			l++
		}
		for sl[r] > pivot {
			r--
		}
		if l <= r {
			sl[l], sl[r] = sl[r], sl[l]
			l++
			r--
		}
	}
	q.Sort(sl[:r+1])
	q.Sort(sl[l:])
}

type Sorter struct {
	s SortingStrategy
}

func (s *Sorter) SetStrategy(sort SortingStrategy) {
	s.s = sort
}

func (s *Sorter) SortArray(sl []int) {
	s.s.Sort(sl)
}

// Responsibility chain
type RequestType string

const (
	TypeA RequestType = "A"
	TypeB RequestType = "B"
)

type Req struct {
	t RequestType
}

type Handler interface {
	HandleRequest(r *Req) bool
	SetNextHandler(h Handler)
}

type RequestHandler struct {
	accepts RequestType
	next    Handler
}

func (h *RequestHandler) SetNextHandler(next Handler) {
	h.next = next
}

func (h *RequestHandler) HandleRequest(req *Req) bool {
	if h.accepts == req.t {
		fmt.Printf("Хэндлер %s принял запрос %s\n", h.accepts, req.t)
		return true
	}
	if h.next != nil {
		return h.next.HandleRequest(req)
	}
	return false
}

// Iterator
type Iterator[T any] interface {
	HasNext() bool
	Next() (T, bool)
}

type ArrayIterator[T any] struct {
	items    []T
	position int
}

func (i *ArrayIterator[T]) HasNext() bool {
	return i.position < len(i.items)
}

func (i *ArrayIterator[T]) Next() (T, bool) {
	if !i.HasNext() {
		var zero T
		return zero, false
	}
	item := i.items[i.position]
	i.position++
	return item, true
}

func main() {
	fmt.Println("Стратегия:")
	sorter := Sorter{s: BubbleSortStrategy{}}
	first := []int{5, 3, 8, 4, 2}
	sorter.SortArray(first)
	fmt.Println("Пузырьковая сортировка:", first)

	sorter.SetStrategy(QuickSortStrategy{})
	second := []int{5, 3, 8, 4, 2}
	sorter.SortArray(second)
	fmt.Println("Быстрая сортировка:", second)

	fmt.Println("Цепочка обязанностей:")
	handlerA := &RequestHandler{accepts: TypeA}
	handlerB := &RequestHandler{accepts: TypeB}
	handlerA.SetNextHandler(handlerB)

	for _, req := range []Req{{TypeA}, {TypeB}, {"C"}} {
		if !handlerA.HandleRequest(&req) {
			fmt.Printf("Для запроса %s нет обработчика\n", req.t)
		}
	}

	fmt.Println("Итератор:")
	var iterator Iterator[int] = &ArrayIterator[int]{items: first}
	for {
		item, ok := iterator.Next()
		if !ok {
			break
		}
		fmt.Println(item)
	}
}
