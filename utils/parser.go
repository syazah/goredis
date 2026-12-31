package utils

import (
	"bufio"
	"io"
	"strconv"
	"strings"
)

func ParseCommands(r io.Reader) ([]string, error) {
	var commandsArray []string
	reader := bufio.NewReader(r)
	numberOfCommands, err := readLength(reader)
	if err != nil || numberOfCommands == 0 {
		return commandsArray, err
	}
	for range numberOfCommands {
		numberOfBytes, bytesErr := readLength(reader)
		if bytesErr != nil {
			return commandsArray, bytesErr
		}
		bytesToRead := make([]byte, numberOfBytes)
		_, readByteError := io.ReadFull(reader, bytesToRead)
		if readByteError != nil {
			return commandsArray, readByteError
		}
		commandsArray = append(commandsArray, string(bytesToRead))
		clrfBytes := make([]byte, 2)
		_, clrfErr := io.ReadFull(reader, clrfBytes)
		if clrfErr != nil {
			return commandsArray, clrfErr
		}
	}
	
	return commandsArray, nil
}

func readLength(reader *bufio.Reader) (int, error) {
	line, err := reader.ReadString('\n')
	if err != nil {
		return 0, err
	}
	length, err := strconv.Atoi(strings.TrimSuffix(line, "\r\n")[1:])
	if err != nil {
		return 0, err
	}
	return length, nil
}
