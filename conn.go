package gows

import (
	"encoding/binary"
	"encoding/json"
	"errors"
	"io"
)

// MessageType represents the type of WebSocket message.
type MessageType int

const (
	TextMessage MessageType = 1
	// BinaryMessage MessageType = 2
	CloseMessage MessageType = 8
	PingMessage  MessageType = 9
	PongMessage  MessageType = 10
)

func (c *Conn) ReadMessage() (messageType MessageType, p []byte, err error) {
	for {
		// Read the first byte of the frame
		b1, err := c.buf.ReadByte()
		if err != nil {
			return 0, nil, err
		}

		fin := b1&0x80 != 0
		// rsv1 := b1&0x40 != 0
		// rsv2 := b1&0x20 != 0
		// rsv3 := b1&0x10 != 0
		opcode := MessageType(b1 & 0x0F)

		// Read the second byte
		b2, err := c.buf.ReadByte()
		if err != nil {
			return 0, nil, err
		}

		mask := b2&0x80 != 0
		payloadLen := int64(b2 & 0x7F)

		if payloadLen == 126 {
			var len16 uint16
			if err := binary.Read(c.buf, binary.BigEndian, &len16); err != nil {
				return 0, nil, err
			}
			payloadLen = int64(len16)
		} else if payloadLen == 127 {
			if err := binary.Read(c.buf, binary.BigEndian, &payloadLen); err != nil {
				return 0, nil, err
			}
		}

		var maskingKey [4]byte
		if mask {
			if _, err := io.ReadFull(c.buf, maskingKey[:]); err != nil {
				return 0, nil, err
			}
		}

		payload := make([]byte, payloadLen)
		if _, err := io.ReadFull(c.buf, payload); err != nil {
			return 0, nil, err
		}

		if mask {
			for i := 0; i < len(payload); i++ {
				payload[i] ^= maskingKey[i%4]
			}
		}

		if !fin {
			// TODO: Handle fragmented messages
			return 0, nil, errors.New("fragmented messages not supported yet")
		}

		switch opcode {
		case CloseMessage:
			c.WriteMessage(CloseMessage, nil)
			c.Close()
			return CloseMessage, nil, io.EOF
		case PingMessage:
			if err := c.WriteMessage(PongMessage, payload); err != nil {
				return 0, nil, err
			}
			continue
		case PongMessage:
			continue
		}

		return opcode, payload, nil
	}
}

// WriteMessage writes a message to the connection.
func (c *Conn) WriteMessage(messageType MessageType, data []byte) error {
	b1 := byte(messageType) | 0x80 // FIN bit set
	if err := c.buf.WriteByte(b1); err != nil {
		return err
	}

	length := len(data)
	if length <= 125 {
		if err := c.buf.WriteByte(byte(length)); err != nil {
			return err
		}
	} else if length <= 65535 {
		if err := c.buf.WriteByte(126); err != nil {
			return err
		}
		if err := binary.Write(c.buf, binary.BigEndian, uint16(length)); err != nil {
			return err
		}
	} else {
		if err := c.buf.WriteByte(127); err != nil {
			return err
		}
		if err := binary.Write(c.buf, binary.BigEndian, uint64(length)); err != nil {
			return err
		}
	}

	if _, err := c.buf.Write(data); err != nil {
		return err
	}

	return c.buf.Flush()
}

// Close closes the underlying network connection without sending or waiting for a close frame.
func (c *Conn) Close() error {
	return c.rwc.Close()
}

// On registers an event handler for a specific event.
func (c *Conn) On(event string, handler EventHandler) {
	c.EventManager.On(event, handler)
}

// Emit sends an event message to the connection.
func (c *Conn) Emit(event string, data interface{}) error {
	msg := EventMessage{
		Event: event,
		Data:  data,
	}
	payload, err := json.Marshal(msg)
	if err != nil {
		return err
	}
	return c.WriteMessage(TextMessage, payload)
}

// Listen starts listening for messages and triggers events.
func (c *Conn) Listen() {
	for {
		_, payload, err := c.ReadMessage()
		if err != nil {
			break
		}
		c.EventManager.HandleMessage(payload)
	}
}
