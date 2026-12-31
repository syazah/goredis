package utils

import (
	"bufio"
	"errors"
	"io"
	"strconv"
	"strings"
)

const LIMIT int = 1000

func ParseCommands(reader *bufio.Reader) ([]string, error) {
	var commandsArray []string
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
	trimmedSuffix := strings.TrimSuffix(line, "\r\n")
	if trimmedSuffix == "" {
		return 0, errors.New("No length found")
	}
	if trimmedSuffix[0:] != "*" && trimmedSuffix[0:] != "$" {
		return 0, errors.New("Currect prefix not present")
	}
	length, err := strconv.Atoi(trimmedSuffix[1:])
	if err != nil {
		return 0, err
	}
	if length < 0 || length > LIMIT {
		return 0, errors.New("length is not in the correct range")
	}
	return length, nil
}
