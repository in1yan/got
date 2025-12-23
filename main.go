package main

import (
	"fmt"
	"net"
	"os"
	"time"
)

func main() {
	file, err := os.ReadFile("torrents/debian-13.2.0-amd64-netinst.iso.torrent")
	if err != nil {
		fmt.Println("Error fetching: ", err)
		return
	}

	td, err := ParseTorrent(file)
	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println(td.Announce)
	fmt.Println(td.InfoHash)
	peers, err := Announce(td.InfoHash, td.Info.Length, 0, 0, td.Announce)
	for i, peer := range peers {
		fmt.Printf("%d:%s:%d\n", i+1, peer.IP, peer.Port)
		conn, err := net.DialTimeout("tcp", peers[0].IP.String()+":"+fmt.Sprintf("%d", peers[0].Port), 3*time.Second)
		if err != nil {
			fmt.Println("Error talking to peers")
			continue
		}

		defer conn.Close()
	}
}
