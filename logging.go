package main

import (
	"fmt"
	"time"
)

func logStart() time.Time {
	start := time.Now()
	fmt.Printf("-- START OF REQUEST: %v--\n", start) 
	return start
}

func logDuration(startTime time.Time) {
	endTime := time.Now()
	duration := endTime.Sub(startTime)
	fmt.Printf("-- END OF REQUEST: %v--\n", endTime)
	fmt.Printf("Request took %v time to complete.\n", duration)
}
