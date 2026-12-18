package main

import (
	"fmt"
)

func RunChanExercise() {

	input := make(chan int, 1)
	output := make(chan int, 1)

	input <- 10

	select {
	case v := <-input:
		fmt.Println("received", v)

	case output <- 20:
		fmt.Println("sent")

	default:
		fmt.Println("default")
	}

	// #######################
	// ch := make(chan int, 1)
	//
	// ch <- 10
	//
	// select {
	// case ch <- 20:
	// 	fmt.Println("sent")
	//
	// default:
	// 	fmt.Println("default")
	// }
	//
	// ####################
	// ch := make(chan int, 1)
	//
	// select {
	// case ch <- 10:
	// 	fmt.Println("sent")
	//
	// default:
	// 	fmt.Println("default")
	// }
	// select {
	// case v := <-ch1:
	// 	fmt.Println("A", v)
	// case v := <-ch2:
	// 	fmt.Println("B", v)
	// }
}
