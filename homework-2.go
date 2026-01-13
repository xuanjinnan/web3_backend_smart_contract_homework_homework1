package main

import (
	"fmt"
	"math"
	"math/rand"
	"sync"
	"sync/atomic"
	"time"
)

func main() {
	fmt.Println("=== pointer ===")
	num := 10
	oldnum := num
	numchange := pointerOne(&num)
	fmt.Printf("oldnum=%d, numchange=%d\n", oldnum, *numchange)

	intArray := []int{1, 2, 3, 4, 5}
	intArrayOld := make([]int, len(intArray))
	copy(intArrayOld, intArray)
	pointerTwo(&intArray)
	fmt.Printf("intArrayOld %v after multi %v \n", intArrayOld, intArray)

	fmt.Println("=== goroutine ===")
	GoroutineOne()
	tasks := []Task{
		{
			Name: "task1",
		},
		{
			Name: "task2",
		},
		{
			Name: "task3",
		},
		{
			Name: "task4",
		},
		{
			Name: "task5",
		},
	}
	GoroutineTwo(tasks)

	fmt.Println("=== objectOriented ===")
	ObjectOrientedOne()
	ObjectOrientedTwo()

	fmt.Println("=== channel ===")
	ChannelOne()
	ChannelTwo()

	fmt.Println("=== Lock ===")
	LockOne()
	LockTwo()
}

// 指针
// 1.题目 ：编写一个Go程序，定义一个函数，该函数接收一个整数指针作为参数，在函数内部将该指针指向的值增加10，然后在主函数中调用该函数并输出修改后的值。
// 考察点 ：指针的使用、值传递与引用传递的区别
func pointerOne(num *int) *int {
	*num = *num + 10
	return num
}

// 2.题目 ：实现一个函数，接收一个整数切片的指针，将切片中的每个元素乘以2。
// 考察点 ：指针运算、切片操作。
func pointerTwo(intArray *[]int) {
	for i := 0; i < len(*intArray); i++ {
		(*intArray)[i] *= 2
	}
}

// Goroutine
// 1.题目 ：编写一个程序，使用 go 关键字启动两个协程，一个协程打印从1到10的奇数，另一个协程打印从2到10的偶数。
// 考察点 ： go 关键字的使用、协程的并发执行。
func GoroutineOne() {
	var wg sync.WaitGroup
	odd := make(chan int)
	even := make(chan int)
	go func() {
		for {
			select {
			case o := <-odd:
				fmt.Println("coroutine1", o)
			}
		}
	}()

	go func() {
		for {
			select {
			case o := <-even:
				fmt.Println("coroutine2", o)
			}
		}
	}()

	for i := 1; i <= 10; i++ {
		if i%2 == 0 {
			even <- i
		} else {
			odd <- i
		}
	}

	wg.Wait()
}

// 2.题目 ：设计一个任务调度器，接收一组任务（可以用函数表示），并使用协程并发执行这些任务，同时统计每个任务的执行时间。
// 考察点 ：协程原理、并发任务调度。
func GoroutineTwo(tasks []Task) {
	//任务执行时间 map
	taskExeTimeMap := make(map[string]float64)
	// 防止主线程不等待 goroutine 结束
	wg := sync.WaitGroup{}
	mu := sync.Mutex{}
	for _, task := range tasks {
		wg.Add(1)
		go func(task Task) {
			defer wg.Done()
			start := time.Now()

			// 模拟任务执行
			task.Do()
			elapsed := time.Since(start)

			// 防止并发赋值
			mu.Lock()
			taskExeTimeMap[task.Name] = elapsed.Seconds()
			mu.Unlock()
		}(task)
	}

	wg.Wait()

	fmt.Println(taskExeTimeMap)
}

type Task struct {
	Name string
}

func (task *Task) Do() {
	time.Sleep(time.Duration(rand.Intn(5)+1) * time.Second)
	fmt.Println("task do")
}

// 面向对象
// 1.题目 ：定义一个 Shape 接口，包含 Area() 和 Perimeter() 两个方法。然后创建 Rectangle 和 Circle 结构体，实现 Shape 接口。在主函数中，创建这两个结构体的实例，并调用它们的 Area() 和 Perimeter() 方法。
// 考察点 ：接口的定义与实现、面向对象编程风格
func ObjectOrientedOne() {
	var rectangle Shape = &Rectangle{width: 10, height: 5}
	var circle Shape = &Circle{radius: 5}
	area := rectangle.Area()
	perimeter := rectangle.Perimeter()
	fmt.Printf("area=%0.2f\n", area)
	fmt.Printf("perimeter=%0.2f\n", perimeter)
	areaarea := circle.Area()
	perimeterperimeter := circle.Perimeter()

	fmt.Printf("areaarea=%0.2f\n", areaarea)
	fmt.Printf("perimeterperimeter=%0.2f\n", perimeterperimeter)
}

type Shape interface {
	Area() float64
	Perimeter() float64
}
type Rectangle struct {
	width, height float64
}
type Circle struct {
	radius float64
}

func (r *Rectangle) Area() float64 {
	return r.width * r.height
}
func (r *Rectangle) Perimeter() float64 {
	return 2 * (r.width + r.height)
}
func (c *Circle) Area() float64 {
	return math.Pi * c.radius * c.radius
}
func (c *Circle) Perimeter() float64 {
	return 2 * math.Pi * c.radius
}

// 2.题目 ：使用组合的方式创建一个 Person 结构体，包含 Name 和 Age 字段，再创建一个 Employee 结构体，组合 Person 结构体并添加 EmployeeID 字段。为 Employee 结构体实现一个 PrintInfo() 方法，输出员工的信息。
// 考察点 ：组合的使用、方法接收者。
func ObjectOrientedTwo() {
	employee := Employee{EmployeeId: 1, Person: Person{Name: "xiaoming", Age: 18}}
	employee.PrintInfo()
	fmt.Println("employee.EmployeeId: ", employee.EmployeeId)
	fmt.Println("employee.Name: ", employee.Name)
	fmt.Println("employee.Age: ", employee.Age)
}

type Person struct {
	Name string
	Age  int
}
type Employee struct {
	EmployeeId int
	Person
}

func (employee *Employee) PrintInfo() {
	fmt.Printf("employee=%v\n", employee)
}

// Channel
// 1.题目 ：编写一个程序，使用通道实现两个协程之间的通信。一个协程生成从1到10的整数，并将这些整数发送到通道中，另一个协程从通道中接收这些整数并打印出来。
// 考察点 ：通道的基本使用、协程间通信。
func ChannelOne() {
	var wg sync.WaitGroup
	wg.Add(2)
	ch1 := make(chan int, 2)
	go func() {
		defer wg.Done()
		defer close(ch1)
		defer func() {
			if err := recover(); err != nil {
				fmt.Println("producer handler err:", err)
			}
		}()
		for i := 1; i <= 10; i++ {
			ch1 <- i
			fmt.Println("producer send", i)
		}
	}()
	go func() {
		defer wg.Done()
		defer func() {
			if err := recover(); err != nil {
				fmt.Println("consumer handler err: ", err)
			}
		}()
		for i := range ch1 {
			time.Sleep(500 * time.Millisecond)
			fmt.Println("consumer receive", i)
		}
	}()
	wg.Wait()
}

// 2.题目 ：实现一个带有缓冲的通道，生产者协程向通道中发送100个整数，消费者协程从通道中接收这些整数并打印。
// 考察点 ：通道的缓冲机制。
func ChannelTwo() {
	const (
		BufferSize = 20
		TotalNum   = 100
	)
	var wg sync.WaitGroup
	wg.Add(2)
	ch1 := make(chan int, BufferSize)
	go func() {
		defer wg.Done()
		defer close(ch1)
		defer func() {
			if err := recover(); err != nil {
				fmt.Println("producer handler err:", err)
			}
		}()
		for i := 1; i <= TotalNum; i++ {
			ch1 <- i
			fmt.Println("producer send", i)
		}
	}()
	go func() {
		defer wg.Done()
		defer func() {
			if err := recover(); err != nil {
				fmt.Println("consumer handler err: ", err)
			}
		}()
		for i := range ch1 {
			fmt.Printf("consumer receive %d，buffer %v/%v\n", i, len(ch1), BufferSize)
		}
	}()
	wg.Wait()
}

// 锁机制
// 1.题目 ：编写一个程序，使用 sync.Mutex 来保护一个共享的计数器。启动10个协程，每个协程对计数器进行1000次递增操作，最后输出计数器的值。
// 考察点 ： sync.Mutex 的使用、并发数据安全。
func LockOne() {
	var wg sync.WaitGroup
	var mu sync.Mutex
	counter := 0
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 1000; j++ {
				mu.Lock()
				counter++
				mu.Unlock()

			}

		}()
	}

	wg.Wait()

	fmt.Println("counter result:", counter)
}

// 2.题目 ：使用原子操作（ sync/atomic 包）实现一个无锁的计数器。启动10个协程，每个协程对计数器进行1000次递增操作，最后输出计数器的值。
// 考察点 ：原子操作、并发数据安全。
func LockTwo() {
	var wg sync.WaitGroup
	var counter int64
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 1000; j++ {
				atomic.AddInt64(&counter, 1)

			}

		}()
	}

	wg.Wait()

	fmt.Println("counter result:", counter)
}
