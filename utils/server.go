package utils

import (
	"fmt"
	"log/slog"
	"net"
)

const DefaultServerPort = ":3000"

type Config struct {
	LnPort string
}
type Server struct {
	Cnf Config
	LN  net.Listener
}

func GetServer(cnf Config) *Server {
	if len(cnf.LnPort) == 0 {
		cnf.LnPort = DefaultServerPort
	}
	ln, err := net.Listen("tcp", cnf.LnPort)
	if err != nil {
		slog.Error("Something went wrong while listening: ", slog.Any("error", err))
		return nil
	}
	slog.Info(fmt.Sprintf("Server is listening on port: %s 🚀", cnf.LnPort))
	return &Server{
		Cnf: cnf,
		LN:  ln,
	}
}

func (srv *Server) Start() error {
	for {
		cnn, err := srv.LN.Accept()
		if err != nil {
			slog.Error("Something went wrong while accepting connection: ", slog.Any("error", err))
			return err
		}
		slog.Info(fmt.Sprintf("Server accepted connection from : %s ❤️", cnn.LocalAddr().String()))
		go HandleConnection(cnn)
	}
}

func HandleConnection(cnn net.Conn) {
	for {
		buffer := make([]byte, 1024)
		n, readErr := cnn.Read(buffer)
		if readErr != nil {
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
