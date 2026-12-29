package main

import "fmt"

func main() {
	artists, err := fetchArtist()
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(artists[0].Name)
}