package utils

import "net"

type Peer struct {
	cnn    net.Conn
	outbox chan []string
}

type PeerMsg struct {
	peer    *Peer
	message []string
}
