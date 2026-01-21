package main

import (
	"fmt"
	"math"
	"strings"
	"sync"
	"time"
)

// SKIPPED THE INTERFACE PORTION FOR NOW
func usedefer() {
	// defer creates a stack and pushed the function inside it, after the main function return it starts running the defer stack codes one by one in LIFO as it is a stack
	defer fmt.Println("world")

	for i := 0; i < 10; i++ {
		defer fmt.Println(i)
	}
	fmt.Println("done")

}

type Vertex struct {
	x, y float64
}

type loc struct {
	Lat, Long float64
}

func printSlice(s []int) {

	fmt.Printf("len=%d cap= %d %v\n", len(s), cap(s), s)
}

func References() {

	// REFERENCES-> 5 types= pointer, slices, functions, channel, map
	// they don't have data themselves
	// ### ZERO VALUE OF REFENRENCE TYPE IS NIL

	//POINTERS
	i, j := 42, 2701

	p := &i         // points to address of i
	fmt.Println(*p) // read i through pointer

	*p = 21 // set i through the pointer

	fmt.Println(i) // it will print 21 as we changed its value using the pointer p

	p = &j       // points to address of j
	*p = *p / 37 // divide j through pointer
	fmt.Println(j)

	// STRUCTS

	V := Vertex{1, 2}

	pa := &V
	pa.x = 1e9

	fmt.Println(V)

	var v1 = Vertex{x: 1}  // y:0 is implicit
	var v2 = Vertex{}      // x:0 and y:0
	var p1 = &Vertex{3, 7} // has type &Vertex

	fmt.Println(v1, v2, p1)

	// ARRAY

	var a [2]string
	a[0] = "Hello"
	a[1] = "World"

	fmt.Println(a[0], a[1])

	primes := [6]int{2, 3, 5, 7, 11, 13}

	fmt.Println(primes)

	// SLICES

	var s []int = primes[1:4]
	fmt.Println("slices", s)

	// an example of real usecase of array and slices

	names := [4]string{
		"John",
		"Paul",
		"Gogo",
		"Ringo",
	}

	fmt.Println(names)

	//slices doesn't have its own data, it justs points to the array
	aa := names[0:2] // length: 2, capacity:4, pointsto: "john"
	b := names[1:3]  // length: 2, capacity:3, pointsto: "paul"

	fmt.Println(aa, b)

	b[0] = "OOO" // first element of b is paul so paul is changed to OOO and since slices only points to array so the value "Paul" will be changed for everyone(names, a, b)
	fmt.Println(aa, b)
	fmt.Println(names)

	//directly intialize slice
	// integerr slice
	q := []int{2, 3, 5, 7, 11, 13}
	printSlice(q)
	//we can create slice from slice as well
	q = q[1:4]
	printSlice(q)
	q = q[:2]
	printSlice(q)
	q = q[1:]
	printSlice(q)

	//boolean slice
	r := []bool{true, false, true, true, false, true}

	fmt.Println(r)

	//slice of structs
	slice := []struct {
		i int
		b bool
	}{
		{2, true},
		{3, false},
		{5, true},
		{7, true},
		{11, false},
		{13, true},
	}
	fmt.Println(slice)

	// ** best practice to initialize slices

	// make is a pre defined function in GO to initialize reference types
	// make takse three params-> type, length, cap(if not given then the default is to be same as length).
	// capactity cannot be less than length, it can be = or >

	aSlice := make([]int, 5)
	print("aSlice")
	// alsice will prit [0,0,0,0,0] as it has 5 length and in Go the implicity value is 0, the overall value of slice will be nil but it wil print [0,0,0,0,0]
	printSlice(aSlice)

	bslice := make([]int, 0, 5)
	print("bslice")
	//it will [] as it has 0 len
	printSlice(bslice)

	cslice := bslice[0:2]
	print("cslice")
	//it will [0,0] because even though the bslice has 0 len it has capacity 5, so cslice will have 2 len and cap will be same as bslice because the cap only gets reduced when we start new slice after the zeroth index but here we are starting from zeroth index only so cap will be same as bslice
	printSlice(cslice)

	dslice := cslice[2:5]
	print("dslice")
	//it will [0,0,0] as the capacity is 5 of cslice so we can slice from 2:5. the len of dslice will be 3 and the cap here will also be 3 as we slice from the second index
	// suppose we have index -> [0,1,2,3,4] for capacity of 5
	// then when we slice from 2:5, we take [2,3,4] hence the capacity will become 3
	printSlice(dslice)

	// **creating 2D Slices

	board := [][]string{
		[]string{"", "", ""},
		[]string{"", "", ""},
		[]string{"", "", ""},
	}

	board[0][0] = "X"
	board[2][2] = "O"
	board[1][2] = "X"
	board[1][0] = "O"
	board[0][2] = "X"

	for i := 0; i < len(board); i++ {
		fmt.Printf("%s\n", strings.Join(board[i], " "))
	}

	//we can think slice is like a dynamic array where we can ad and remove elements so now we will see how we can add elements to slice
	var sliceee []int
	// len=0, cap=0
	printSlice(sliceee)

	//append will add 1 to the slice and +1 to cap
	sliceee = append(sliceee, 1)
	// len= 1,cap=1
	printSlice(sliceee)

	//now append will add 2 to the slice and +1 to cap
	sliceee = append(sliceee, 2)
	// len=2 , cap=2
	printSlice(sliceee)

	// now append will add 3 to the slice and *2 to cap
	sliceee = append(sliceee, 3)
	// len=3, cap=4
	printSlice(sliceee)

	// now append will add 4 to the slice and do nothing to cap as it already has enough capacity to add the 4 to slice
	sliceee = append(sliceee, 4)
	// len=4, cap=4
	printSlice(sliceee)

	// now append will add 5 to the slice and *2 to cap
	sliceee = append(sliceee, 5)
	// len=5, cap=8
	printSlice(sliceee)

	fmt.Println("\n\n now we will run a loop to understand the working of append in more detail")

	var nums []int

	for i := 0; i < 20; i++ {
		nums = append(nums, i)
		fmt.Printf("Length %d, Capacity %d\n", len(nums), cap(nums))
	}

}
func maps() {

	// MAPS-> key value pair
	// ### use struct whenever you want to store values and maps when you have to find something quickly

	var m = make(map[string]loc)

	m["BEll labs"] = loc{
		40.6834345, -73.12343455,
	}

	fmt.Println(m)

	// another way to initialize map

	var ma = map[string]loc{
		"BEll labs": loc{
			40.6834345, -73.12343455,
		},

		"Google": loc{
			48.6834345, -23.12343455,
		},
	}

	fmt.Println(ma)

	// ### we can't initialize map using var syntax, will get panic/error
	//use make or literal syntax
	// literal synxtax-> m:= map[string]int{}

	// way to manipulate map

	maps := make(map[string]int)

	maps["Answer"] = 42
	fmt.Println("The value ", maps["Answer"])

	maps["Answer"] = 48
	fmt.Println("The value ", maps["Answer"])

	delete(maps, "Answer")
	// now we will get 0 as the answer
	fmt.Println("The value ", maps["Answer"])

	// to check whether the value is acutally 0 or Go has put the default 0

	//if the value exists then at v we get the value and ok is a boolean to check whether the value acutally exists or not
	// ok-> false --> value doesn't exist--> Go has put default )
	// ok-> true --> Value exists --> the acutal value is 0 or something else
	v, ok := maps["Answer"]

	fmt.Println("The value is", v, "Present?", ok)

	// to print all the key value pair of map
	maps["Answer"] = 42
	maps["Answerpart2"] = 500
	for key, value := range maps {
		fmt.Println(key, value)
	}

}

// generic functions--> generic type of paramters
// we can use same function for integer,string
func Index[T comparable](s []T, x T) int {
	for i, v := range s {
		if v == x {
			return i
		}
	}
	return -1

}
func generic() {
	// creating a integer slice
	si := []int{10, 20, 30, 15, -10}

	fmt.Println(Index(si, 15))

	// creating a integer slice
	ss := []string{"foo", "bar", "baz"}

	fmt.Println(Index(ss, "jaja"))
}

// related to concurreny
func say(s string) {
	for i := 0; i < 5; i++ {
		time.Sleep(100 * time.Millisecond)
		fmt.Println(s)
	}
}

// chan is a reference type
// it is  used to communicate betweem two go routine
func sum(s []int, c chan int) {
	sum := 0

	for _, v := range s {
		sum += v
	}

	c <- sum // send sum to c
}

func fibonnaci(n int, c chan int) {
	x, y := 0, 1

	for i := 0; i < n; i++ {
		c <- x
		x, y = y, x+y
	}
	// informing the other go routine that chanel use is finisdhed
	close(c)
}

func concurr() {
	// by adding go as prefix while running the functon this creates a new go routine which runs concurrently with the main go routine
	go say("world")
	say("hello")

	//In go functions, all the function are run in the main go routine
	//can think of threads but is entirely different, not handled by OS as threads, it is handled by Go scheduler

	// go routines are very light weight

	// concurrency is executing tasks in the most efficient order, not necessarily means that they run parrallely
	// the order is not specified in concurrency
	// different from parallelism

	// we use channels to send data between two go routines

	s := []int{5, 5, 5, -10, 50, -5}

	c := make(chan int)

	// we can divide work to get results faster and communicate bwteen rtghem using chan
	go sum(s[:len(s)/2], c)
	go sum(s[len(s)/2:], c)

	x, y := <-c, <-c

	fmt.Println(x, y, x+y)

	// 2 types of chanel -> unbuffered and buffered

	// buffered type chanel creates a queue where one go routine(GR) keeps pushing in the queue and the other GR will take the data as need so this makes it a lot more flexible

	// where as in an unbuffered, the channel is just a tunnel it will pushing the codes and if the other GR doesn't work in the same speed then it can become a problem

	// can maximum push 2 elements
	ch := make(chan int, 2)

	ch <- 1
	ch <- 2

	fmt.Println(<-ch)
	fmt.Println(<-ch)

	// main go routine has to wait for othr go routines spawned from it to finish
	// chanel is used for communicating/passin data
	// close is a pre defined function to tell that the sharing of data is finished through chanels

	chacha := make(chan int, 10)
	go fibonnaci(cap(chacha), chacha)
	for i := range chacha {
		fmt.Println(i)
	}

	// undertanding select usecase in go routines
	tick := time.Tick(100 * time.Millisecond)
	boom := time.Tick(500 * time.Millisecond)

	for {
		select {
		case <-tick:
			fmt.Println("tick.")
		case <-boom:
			fmt.Println("boom!")
			return
		default:
			fmt.Println("    .")
			time.Sleep(50 * time.Millisecond)
		}
	}

	// in 1st iteration-> time =0 and we sleep for 50 -> prints "   ."
	// 2nd iteration-> time is 50 and again we sleep for 50 -> prints "   ."
	// 3rd iteration -> time is 100 -> prints tick
	// and so onn..... until in the 15 iteration when time is 500 and boom get printed and return runs

}

// without using mutex if we try to mutate the map concurrently, we will get error
type Counter struct {
	v map[string]int
}

func (c *Counter) Inc(key string) {
	c.v[key]++
}
func (c *Counter) Value(key string) int {
	return c.v[key]
}

// use mutex if you want to mutate(change) map concurrently
type SafeCounter struct {
	mu sync.Mutex
	v  map[string]int
}

func (c *SafeCounter) Inc(key string) {
	c.mu.Lock()
	// lock so only one go routine can access the map c.v
	c.v[key]++
	c.mu.Unlock()
}
func (c *SafeCounter) Value(key string) int {
	c.mu.Lock()
	// after this function return the defer code will run
	defer c.mu.Unlock()
	return c.v[key]

}
func main() {
	// if we use this we will run into error because we don't use mute lock and unlock
	// c := Counter{v: make(map[string]int)}
	c := SafeCounter{v: make(map[string]int)}

	for i := 0; i < 1000; i++ {
		go c.Inc("somekey")
	}
	time.Sleep(time.Second)
	fmt.Println(c.Value("somekey"))

}

// this is a method
// (v Vertex) is called a reciever, it is just an instance of the stuct not acutally a variable
//
//	think of it like a explicity defined function for struct Vertex
func (v Vertex) Abs() float64 {
	// now we can use the fields of the struct
	return math.Sqrt(v.x*v.x + v.y*v.y)
}

// custom defined type
type MyFloat float64

func (f MyFloat) Met() float64 {
	if f < 0 {
		return float64(-f)
	}
	return float64(f)
}

// we can also create pointer recievers in methods so that the passed value from main function also gets chnaged
func (v *Vertex) Scale(f float64) {
	v.x = v.x * f
	v.y = v.y * f
}
func Methods() {
	// METHODS
	v := Vertex{3, 4}

	fmt.Println(v.Abs())

	f := MyFloat(math.Sqrt2)

	fmt.Println(f.Met())

	f = -1.7231

	fmt.Println(f.Met())

	// this will change the v to {6,8}
	v.Scale(2) // we can also write Scale(&v, 2)
	fmt.Println(v)

	// ### NEVER mix both value reciever and pointer reciever
	// make all the methods as value reciever or pointer reciever but NEVER MIX

}
