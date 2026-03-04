package main

import (
	"fmt"
	"net"
	"os"
	"time"

	"github.com/in1yan/got/message"
	"github.com/in1yan/got/parser"
)

func main() {
	fmt.Println(message.Greet())
	file, err := os.ReadFile("torrents/debian-13.2.0-amd64-netinst.iso.torrent")
	var resp Handshake
	if err != nil {
		fmt.Println("Error fetching: ", err)
		return
	}

	td, err := parser.ParseTorrent(file)
	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println(td.Announce)
	fmt.Println(td.InfoHash)
	pid := GeneratePeerID()
	peers, err := Announce(pid, td.InfoHash, td.Info.Length, 0, 0, td.Announce)
	for i, peer := range peers {
		fmt.Printf("%d:%s:%d\n", i+1, peer.IP, peer.Port)
		conn, err := net.DialTimeout("tcp", peer.IP.String()+":"+fmt.Sprintf("%d", peers[0].Port), 3*time.Second)
		if err != nil {
			fmt.Println("Error talking to peers")
			continue
		}
		resp, err = InitiateHandshake(conn, Handshake{Pid: pid, Pstr: "BitTorrent protocol", Infohash: td.InfoHash})
		if err != nil {
			fmt.Println(err)
			continue
		}
		conn.Close()
		time.Sleep(500 * time.Millisecond)
		break
	}
	fmt.Println(resp)
}
