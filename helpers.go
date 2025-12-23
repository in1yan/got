package main

import (
	"bytes"
	"crypto/rand"
	"encoding/binary"
	"fmt"
	"io"
	"net"
	"net/http"
)

type Peer struct {
	IP   net.IP
	Port uint16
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

func Announce(infohash []byte, left int, downloaded int, uploaded int, announce string) ([]Peer, error) {
	announceURL := announce +
		"?info_hash=" + UrlEncodeBytes(infohash) +
		"&peer_id=" + UrlEncodeBytes(GeneratePeerID()) +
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
	decoded, _, err := Decode(body)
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
