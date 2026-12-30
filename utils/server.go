package utils

import (
	"fmt"
	"io"
	"log/slog"
	"net"
	"sync"
)

const DefaultServerPort = ":3000"

type Config struct {
	LnPort string
}
type Server struct {
	Cnf   Config
	LN    net.Listener
	peers map[string]Peers
	mx    sync.Mutex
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
		Cnf:   cnf,
		LN:    ln,
		peers: make(map[string]Peers),
	}, nil
}

func (srv *Server) Start() error {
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
		srv.mx.Lock()
		delete(srv.peers, cnn.RemoteAddr().String())
		srv.mx.Unlock()
		slog.Info("Number Of Clients: ", slog.Any("connected", len(srv.peers)))
		cnn.Close()
	}()

	srv.mx.Lock()
	srv.peers[cnn.RemoteAddr().String()] = Peers{
		cnn: cnn,
	}
	slog.Info("Number Of Clients: ", slog.Any("connected", len(srv.peers)))
	srv.mx.Unlock()
	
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

		_, writeErr := cnn.Write([]byte("Recieved Message " + msg))
		if writeErr != nil {
			slog.Error("Something went wrong while writing: ", slog.Any("error", writeErr))
			return
		}
	}
}
