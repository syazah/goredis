package utils

import (
	"fmt"
	"io"
	"log/slog"
	"net"
)

const DefaultServerPort = ":3000"

type Config struct {
	LnPort string
}
type Server struct {
	Cnf          Config
	LN           net.Listener
	peers        map[string]Peer
	peerMsg      chan PeerMsg
	clientJoined chan net.Conn
	clientLeft   chan net.Conn
}

func GetServer(cnf Config) (*Server, error) {
	if len(cnf.LnPort) == 0 {
		cnf.LnPort = DefaultServerPort
	}
	ln, err := net.Listen("tcp", cnf.LnPort)

	if err != nil {
		slog.Error("Something went wrong while listening: ", slog.Any("error", err))
		return nil, err
	}
	slog.Info(fmt.Sprintf("Server is listening on port: %s 🚀", cnf.LnPort))

	return &Server{
		Cnf:          cnf,
		LN:           ln,
		peers:        make(map[string]Peer),
		peerMsg:      make(chan PeerMsg),
		clientJoined: make(chan net.Conn),
		clientLeft:   make(chan net.Conn),
	}, nil
}

func (srv *Server) Start() error {
	go Broadcast(srv)
	for {
		cnn, err := srv.LN.Accept()
		if err != nil {
			slog.Error("Something went wrong while accepting connection: ", slog.Any("error", err))
			return err
		}
		go HandleConnection(cnn, srv)
	}
}

func HandleConnection(cnn net.Conn, srv *Server) {
	defer func() {
		srv.clientLeft <- cnn
		cnn.Close()
	}()

	srv.clientJoined <- cnn
	buffer := make([]byte, 1024)

	for {
		n, readErr := cnn.Read(buffer)
		if readErr != nil {
			if readErr == io.EOF {
				return
			}
			slog.Error("Something went wrong while reading: ", slog.Any("error", readErr))
			return
		}

		msg := string(buffer[:n])
		srv.peerMsg <- PeerMsg{
			peer: Peer{
				cnn: cnn,
			},
			message: msg,
		}
	}
}

func Broadcast(srv *Server) {
	for {
		select {
		case clientConn := <-srv.clientJoined:
			srv.peers[clientConn.RemoteAddr().String()] = Peer{
				cnn: clientConn,
			}
			slog.Info("Number Of Clients: ", slog.Any("connected", len(srv.peers)))
		case clientConn := <-srv.clientLeft:
			delete(srv.peers, clientConn.RemoteAddr().String())
			slog.Info("Number Of Clients: ", slog.Any("connected", len(srv.peers)))
		case <-srv.peerMsg:
			for currMsg := range srv.peerMsg {
				for _, v := range srv.peers {
					if v.cnn != currMsg.peer.cnn {
						go v.cnn.Write([]byte(currMsg.peer.cnn.RemoteAddr().String() + " " + currMsg.message))
					}
				}
			}
		}
	}
}
