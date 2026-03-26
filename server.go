package gows

import (
	"bufio"
	"crypto/sha1"
	"encoding/base64"
	_ "encoding/binary"
	"errors"
	"io"
	"net"
	"net/http"
	"strings"
)

// Conn represents a WebSocket connection.
type Conn struct {
	rwc           net.Conn
	buf           *bufio.ReadWriter
	*EventManager // Embed para permitir conn.On() directamente
}

// Upgrader handles the WebSocket handshake.
type Upgrader struct {
	// ReadBufferSize and WriteBufferSize specify the I/O buffer sizes.
	// If a buffer size is zero, then a default value is used.
	ReadBufferSize  int
	WriteBufferSize int
}

// Upgrade upgrades the HTTP server connection to the WebSocket protocol.
func (u *Upgrader) Upgrade(w http.ResponseWriter, r *http.Request) (*Conn, error) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return nil, errors.New("websocket: method not GET")
	}

	if !tokenListContainsValue(r.Header, "Connection", "upgrade") {
		http.Error(w, "Bad Request", http.StatusBadRequest)
		return nil, errors.New("websocket: could not find connection header with token 'upgrade'")
	}

	if !tokenListContainsValue(r.Header, "Upgrade", "websocket") {
		http.Error(w, "Bad Request", http.StatusBadRequest)
		return nil, errors.New("websocket: could not find upgrade header with token 'websocket'")
	}

	if r.Header.Get("Sec-WebSocket-Version") != "13" {
		http.Error(w, "Bad Request", http.StatusBadRequest)
		return nil, errors.New("websocket: unsupported version")
	}

	challengeKey := r.Header.Get("Sec-WebSocket-Key")
	if challengeKey == "" {
		http.Error(w, "Bad Request", http.StatusBadRequest)
		return nil, errors.New("websocket: missing Sec-WebSocket-Key")
	}

	hj, ok := w.(http.Hijacker)
	if !ok {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return nil, errors.New("websocket: response does not implement http.Hijacker")
	}

	conn, buf, err := hj.Hijack()
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return nil, err
	}

	acceptKey := computeAcceptKey(challengeKey)

	buf.WriteString("HTTP/1.1 101 Switching Protocols\r\n")
	buf.WriteString("Upgrade: websocket\r\n")
	buf.WriteString("Connection: Upgrade\r\n")
	buf.WriteString("Sec-WebSocket-Accept: " + acceptKey + "\r\n")
	buf.WriteString("\r\n")
	if err := buf.Flush(); err != nil {
		conn.Close()
		return nil, err
	}

	return &Conn{
		rwc:          conn,
		buf:          buf,
		EventManager: NewEventManager(), // Inicializamos el embedded struct
	}, nil
}

func tokenListContainsValue(header http.Header, name, value string) bool {
	v := header.Get(name)
	for _, s := range strings.Split(v, ",") {
		if strings.EqualFold(strings.TrimSpace(s), value) {
			return true
		}
	}
	return false
}

var keyGUID = []byte("258EAFA5-E914-47DA-95CA-C5AB0DC85B11")

func computeAcceptKey(challengeKey string) string {
	h := sha1.New()
	h.Write([]byte(challengeKey))
	h.Write(keyGUID)
	return base64.StdEncoding.EncodeToString(h.Sum(nil))
}

// Server maneja las conexiones y eventos globales.
type Server struct {
	onConnection func(*Conn) // Handler específico y tipado para conexiones
	// Aquí podrías agregar: Rooms *RoomManager
}

// NewServer crea una nueva instancia del servidor.
func NewServer() *Server {
	return &Server{
		// Inicialización por defecto
	}
}

// OnConnection registra el callback que se ejecuta cuando un cliente se conecta.
// Esto mejora la DX evitando el casting manual de interfaces.
func (s *Server) OnConnection(handler func(*Conn)) {
	s.onConnection = handler
}

// ServeHTTP maneja las solicitudes HTTP entrantes.
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	upgrader := Upgrader{}
	conn, err := upgrader.Upgrade(w, r)
	if err != nil {
		return
	}

	// Ejecutar el handler de conexión si está definido
	if s.onConnection != nil {
		s.onConnection(conn)
	}

	// Iniciar el bucle de lectura para esta conexión
	go conn.ReadLoop()
}

// ReadLoop escucha mensajes entrantes del WebSocket.
func (c *Conn) ReadLoop() {
	defer c.rwc.Close()
	for {
		// 1. Leer el encabezado del frame (2 bytes mínimos)
		header := make([]byte, 2)
		_, err := io.ReadFull(c.buf, header)
		if err != nil {
			break
		}

		// Lógica simplificada de lectura de Frame (solo para texto y payloads pequeños < 125 bytes)
		// payloadLen := int(header[1] & 0x7F)
		// maskBit := header[1] & 0x80

		// Nota: Para una implementación robusta, debes manejar frames extendidos y fragmentación.
		// Aquí asumimos un frame simple enmascarado para que funcione el ejemplo.

		payloadLen := int(header[1] & 0x7F)

		mask := make([]byte, 4)
		_, err = io.ReadFull(c.buf, mask)
		if err != nil {
			break
		}

		payload := make([]byte, payloadLen)
		_, err = io.ReadFull(c.buf, payload)
		if err != nil {
			break
		}

		// Des-enmascarar
		for i := 0; i < payloadLen; i++ {
			payload[i] ^= mask[i%4]
		}

		// Procesar el mensaje como un evento JSON
		c.HandleMessage(payload) // Llamada directa gracias al embedding
	}
}
