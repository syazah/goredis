package utils

import (
	"bufio"
	"errors"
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
	peers        map[string]*Peer
	peerMsg      chan PeerMsg
	clientJoined chan *Peer
	clientLeft   chan *Peer
	store        map[string]string
}

// Getting the server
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
		peers:        make(map[string]*Peer),
		peerMsg:      make(chan PeerMsg),
		clientJoined: make(chan *Peer),
		clientLeft:   make(chan *Peer),
		store:        make(map[string]string),
	}, nil
}

// Starting the server
func (srv *Server) Start() error {
	go broadcast(srv)
	for {
		cnn, err := srv.LN.Accept()
		if err != nil {
			slog.Error("Something went wrong while accepting connection: ", slog.Any("error", err))
			return err
		}
		peer := &Peer{
			cnn:    cnn,
			outbox: make(chan string, 64),
		}
		go handleConnection(peer, srv)
	}
}

func handleConnection(peer *Peer, srv *Server) {
	defer func() {
		srv.clientLeft <- peer
		peer.cnn.Close()
	}()
	go writer(peer)
	srv.clientJoined <- peer

	reader := bufio.NewReader(peer.cnn)

	for {
		commandsArray, readErr := ParseCommands(reader)
		if readErr != nil {
			if readErr == io.EOF {
				return
			}
			slog.Error("Something went wrong while reading: ", slog.Any("error", readErr))
			return
		}

		srv.peerMsg <- PeerMsg{
			peer:    peer,
			message: commandsArray,
		}
	}
}

func broadcast(srv *Server) {
	for {
		select {
		case peer := <-srv.clientJoined:
			srv.peers[peer.cnn.RemoteAddr().String()] = peer
			slog.Info("Number Of Clients: ", slog.Any("connected", len(srv.peers)))

		case peer := <-srv.clientLeft:
			delete(srv.peers, peer.cnn.RemoteAddr().String())
			close(peer.outbox)
			slog.Info("Number Of Clients: ", slog.Any("connected", len(srv.peers)))

		case currMsg := <-srv.peerMsg:
			v := srv.peers[currMsg.peer.cnn.RemoteAddr().String()]
			result, resultErr := performStoreOperation(currMsg.message, srv.store)
			if resultErr != nil {
				v.cnn.Close()
			}
			select {
			case v.outbox <- result:
			default:
				v.cnn.Close()
			}
		}
	}
}

func performStoreOperation(commandsArray []string, store map[string]string) (string, error) {
	if len(commandsArray) < 2 {
		return "", errors.New("Invalid size for commands array")
	}
	operation := commandsArray[0]
	key := commandsArray[1]
	var value string
	if len(commandsArray) > 2 {
		value = commandsArray[2]
	}
	switch operation {
	case "SET":
		store[key] = value
		return "+OK\r\n", nil
	case "GET":
		getValue, ok := store[key]
		if ok != true {
			return "", errors.New("Something went wrong while getting the key")
		}
		return fmt.Sprintf("$%d\r\n%s\r\n", len(getValue), getValue), nil

	default:
		return "", nil
	}
}

func writer(peer *Peer) {
	for value := range peer.outbox {
		_, err := peer.cnn.Write([]byte(value))
		if err != nil {
			slog.Error("Got error while writing for peer", slog.Any(":", peer.cnn))
			peer.cnn.Close()
		}
	}
}
