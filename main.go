package main

import (
	"fmt"
	"time"

	"github.com/jegasape/TQDMC/cache"
)

func main() {
	c := cache.NewCache(1 * time.Second)
	c.Set("status", "ok")

	v, f := c.Get("key")
	fmt.Println("v:", v, "e:", f)

	time.Sleep(2 * time.Second)

	v1, f1 := c.Get("pepa")
	fmt.Println("v:", v1, "e:", f1)

	for i := range 10 {
		go func(i int) {
			key := fmt.Sprintf("v: %d", i)
			c.Set(key, i)
			v, f := c.Get(key)
			fmt.Printf("cc %d, vv: %v, e: %v\n", i, v, f)
		}(i)
	}

	time.Sleep(1 * time.Second)
}
