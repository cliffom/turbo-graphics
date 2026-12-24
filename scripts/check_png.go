//go:build ignore

// Decode each referenced image, including its pixel data.
package main

import (
	"image/png"
	"log"
	"os"
)

func main() {
	for _, name := range os.Args[1:] {
		f, err := os.Open(name)
		if err != nil {
			log.Fatal(err)
		}
		_, err = png.Decode(f)
		f.Close()
		if err != nil {
			log.Fatalf("%s: %v", name, err)
		}
	}
}
