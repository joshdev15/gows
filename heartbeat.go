package gows

import (
	"time"
)

// HeartbeatConfig configures the heartbeat mechanism.
type HeartbeatConfig struct {
	Interval time.Duration
	Timeout  time.Duration
}

// StartHeartbeat starts sending ping messages to the connection at regular intervals.
func (c *Conn) StartHeartbeat(config HeartbeatConfig) {
	ticker := time.NewTicker(config.Interval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			if err := c.WriteMessage(PingMessage, nil); err != nil {
				c.Close()
				return
			}
		}
	}
}
