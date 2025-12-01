package main

import (
	"bufio"
	"crypto/md5"
	"encoding/hex"
	"log"
	"os"
	"sync"
)

func main() {
	file_path := os.Args[1]

	file, err := os.Open(file_path)
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	var wg sync.WaitGroup

	for scanner.Scan() {
		text := scanner.Text()

		wg.Add(1)
		go hash(&wg, text) // must NOT block forever
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	wg.Wait()
}

/*
func append(filename string) {
	f, err := os.OpenFile(filename, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		log.Fatal(err)
	}

	if _, err := f.Write([]byte("appended some data\n")); err != nil {
		log.Fatal(err)
	}

	if err := f.Close(); err != nil {
		log.Fatal(err)
	}
}
*/

func hash(wg *sync.WaitGroup, text string) {
	defer wg.Done()
	hash := md5.Sum([]byte(text))
	println(hex.EncodeToString(hash[:]))
}
