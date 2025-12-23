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

	fmt.Println(td.InfoHash)

	left := td.Info.Length
	announceUrl := td.Announce +

		"?info_hash=" + UrlEncodeBytes(td.InfoHash) +

		"&peer_id=" + UrlEncodeBytes(GeneratePeerID()) +

		"&port=6881" +

		"&uploaded=0" +

		"&downloaded=0" +

		"&left=" + fmt.Sprintf("%d", left) +
		"&compact=1"

	resp, err := http.Get(announceUrl)
	if err != nil {
		fmt.Println("Error fetching: ", err)
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Println("Error fetching: ", err)
	}
	fmt.Println(string(body))
	decoded, _, err := Decode(body)
	if err != nil {
		fmt.Println("Error decoding resp: ", err)
	}
	fmt.Print(decoded)
}
