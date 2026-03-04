package main

import (
	"bytes"
	"crypto/rand"
	"encoding/binary"
	"fmt"
	"io"
	"net"
	"net/http"

	"github.com/in1yan/got/parser"
)

type Peer struct {
	IP   net.IP
	Port uint16
}

type Handshake struct {
	Pid      []byte
	Pstr     string
	Infohash []byte
}

func UrlEncodeBytes(b []byte) string {
	var buf bytes.Buffer
	for _, c := range b {
		buf.WriteString(fmt.Sprintf("%%%02X", c))
	}
	return buf.String()
}

func GeneratePeerID() []byte {
	peerID := make([]byte, 20)

	copy(peerID[0:8], []byte("-GO0001-"))

	_, err := rand.Read(peerID[8:])
	if err != nil {
		panic(err)
	}

	return peerID
}

func Announce(peerID []byte, infohash []byte, left int, downloaded int, uploaded int, announce string) ([]Peer, error) {
	announceURL := announce +
		"?info_hash=" + UrlEncodeBytes(infohash) +
		"&peer_id=" + UrlEncodeBytes(peerID) +
		"&port=6881" +
		"&uploaded=" + fmt.Sprintf("%d", uploaded) +
		"&downloaded=" + fmt.Sprintf("%d", downloaded) +
		"&left=" + fmt.Sprintf("%d", left) +
		"&compact=1"

	resp, err := http.Get(announceURL)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	decoded, _, err := parser.Decode(body)
	if err != nil {
		return nil, err
	}

	respMap, ok := decoded.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("invalid tracker response")
	}

	peersValue, ok := respMap["peers"]
	if !ok {
		return nil, fmt.Errorf("tracker response missing peers")
	}

	peersBytes, ok := peersValue.(string)
	if !ok {
		return nil, fmt.Errorf("tracker did not return compact peer list")
	}

	rawPeers := []byte(peersBytes)
	if len(rawPeers)%6 != 0 {
		return nil, fmt.Errorf("invalid compact peer list length")
	}

	peers, err := unmarshel(rawPeers)
	if err != nil {
		return nil, err
	}
	return peers, nil
}
func unmarshel(peers []byte) ([]Peer, error) {
	const ps = 6
	numpeers := len(peers) / ps
	result := make([]Peer, numpeers)
	for i := 0; i < numpeers; i++ {
		offset := i * ps
		result[i].IP = net.IP(peers[offset : offset+4])
		result[i].Port = binary.BigEndian.Uint16(peers[offset+4 : offset+6])
	}
	return result, nil
}

func InitiateHandshake(conn net.Conn, hs Handshake) (Handshake, error) {
	buf, err := build_handshake(hs)
	if err != nil {
		return Handshake{}, err
	}
	_, err = conn.Write(buf)
	if err != nil {
		return Handshake{}, err
	}
	resp := make([]byte, 68)
	_, err = io.ReadFull(conn, resp)
	if err != nil {
		return Handshake{}, err
	}
	if resp[0] != 19 || string(resp[1:20]) != "BitTorrent protocol" {
		return Handshake{}, fmt.Errorf("Invalid Handshake")
	}
	if !bytes.Equal(resp[28:48], hs.Infohash) {
		return Handshake{}, fmt.Errorf("Infohash mismatch")
	}
	// fmt.Println(resp)
	result := Handshake{}
	result.Pstr = string(resp[1:20])
	result.Pid = resp[48:68]
	result.Infohash = resp[28:48]
	return result, nil
}

func build_handshake(hs Handshake) ([]byte, error) {
	buf := make([]byte, 68)
	buf[0] = 19
	copy(buf[1:20], []byte(hs.Pstr))
	copy(buf[28:48], hs.Infohash)
	copy(buf[48:68], hs.Pid)
	return buf, nil
}
