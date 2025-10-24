package main

import (
	"fmt"
	"os"
	"syscall"
	"time"
)

// #include "settime.h"
import "C"

func SetSystemTime(t time.Time) error {
	sec := t.Unix()
	nsec := t.Nanosecond()

	ret := C.set_time(C.long(sec), C.long(nsec))

	if ret != 0 {
		errno := -int(ret)
		return fmt.Errorf("clock_settime failed with error: %s (errno %d). Note: This operation often requires root privileges (sudo)", syscall.Errno(errno), errno)
	}
	return nil
}

func main() {
	var t = time.Now()
	err := SetSystemTime(t)
	if err != nil {
		fmt.Printf("❌ ERROR: Could not set time: %v\n", err)

		if os.IsPermission(err) {
			fmt.Println("HINT: Try running the program with 'sudo'.")
		}
		os.Exit(1)
	}

	currentTime := time.Now()
	diff := t.Sub(currentTime)

	if diff > -1*time.Second && diff < time.Second {
		fmt.Printf("✅ SUCCESS: Time set successfully!\n")
		fmt.Printf("Current system time is now: %s\n", currentTime.Format(time.RFC3339Nano))
	} else {
		fmt.Printf("⚠️ WARNING: Time set, but verification is off. New time: %s, Current time: %s\n", t.Format(time.RFC3339Nano), currentTime.Format(time.RFC3339Nano))
	}
}
