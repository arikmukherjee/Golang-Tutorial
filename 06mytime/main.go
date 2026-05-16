package main

import (
	"fmt"
	"time"
)

func main()  {
	fmt.Println("Welcome to time study")
	presentTime := time.Now()
	fmt.Println("Present time is ", presentTime)

	/* 
	01-02-2006 15:04:05 Monday is the reference time in Go for formatting time. It represents the specific date and time of January 2, 2006, at 3:04:05 PM on a Monday. When you use this format string, Go will replace the corresponding parts with the actual values from the presentTime variable.*/
	fmt.Println("Present time in another format ", presentTime.Format("01-02-2006 15:04:05 Monday")) 
	
	//creating a custom time
	createdTime := time.Date(2020, time.April, 5, 10, 30, 0, 0, time.UTC)
	fmt.Println("Created time is ", createdTime)

	time.Sleep(10 * time.Second) //holds the execution for 10 seconds
}

/*
$env:GOOS="linux" go build // building for linux in windows
$env:GOOS="windows" go build // building for windows in linux
$env:GOOS="darwin" go build // building for mac in windows or linux
*/