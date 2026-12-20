package main

import (
	"fmt"
	"os"
	"os/signal"
	"sync"

	"prushton.com/mtd/discord"
	"prushton.com/mtd/types"
)

var wg sync.WaitGroup

func main() {
	to_discord := make(chan int, 64)                 // buffered; make(chan T) for unbuffered (rendezvous)
	fr_discord := make(chan types.AgnosticEvent, 64) // buffered; make(chan T) for unbuffered (rendezvous)

	wg.Add(1)
	go func() {
		defer wg.Done()
		discord.Init_thread(to_discord, fr_discord)
	}()

	sigch := make(chan os.Signal, 1)
	signal.Notify(sigch, os.Interrupt)

loop:
	for {
		select {
		case v := <-fr_discord:
			fmt.Println(v)
		case <-sigch:
			break loop
		}
	}

	to_discord <- discord.Kill

	wg.Wait()
}
