package message

const (
	MsgChoke      uint8 = 0
	MsgUnchoke    uint8 = 1
	MsgInterested uint8 = 2
	MsgBitfield   uint8 = 3
)

type Message struct {
	ID      uint8
	Payload [][]byte
}

func Seralize(m Message) []byte {
	length := uint32(len(m.Payload) + 1)
	buf := make([]byte, 4+length)
	copy(buf[:4], length)
	buf[4] = m.ID
	copy(buf[5:], m.Payload)

}
