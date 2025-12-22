package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
)

func main() {
	file, err := os.ReadFile("torrents/invincible-compendiums_archive.torrent")

	if err != nil {
		fmt.Println("Error fetching: ", err)
	}
	td, err := ParseTorrent(file)
	if err != nil {
		fmt.Println(err)
	}
	fmt.Println(td.Announce)
	resp, err := http.Get(td.Announce)
	if err != nil {
		fmt.Println("Error fetching: ", err)
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Println("Error fetching: ", err)
	}
	fmt.Println(string(body))
}
