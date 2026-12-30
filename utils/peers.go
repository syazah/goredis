package utils

import "net"

type Peer struct {
	cnn net.Conn
}

type PeerMsg struct {
	peer    Peer
	message string
}
