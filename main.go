package main

import (
	"os"
	"os/signal"
	"sync"

	"prushton.com/mtd/discord"
)

var wg sync.WaitGroup

func main() {
	ch := make(chan int, 64) // buffered; make(chan T) for unbuffered (rendezvous)
	ch <- discord.A

	wg.Add(1)
	go func() {
		defer wg.Done()
		discord.Init_thread(ch)
	}()

	sigch := make(chan os.Signal, 1)
	signal.Notify(sigch, os.Interrupt)
	<-sigch

	ch <- discord.Kill

	wg.Wait()
}
