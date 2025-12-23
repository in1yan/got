package main

import (
	"bytes"
	"crypto/rand"
	"fmt"
)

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
