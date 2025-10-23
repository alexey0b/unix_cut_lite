package utils

import (
	"fmt"
	"io"
	"log"
)

func CloseOrLog(closer io.Closer) {
	if err := closer.Close(); err != nil {
		log.Default().Println("Warning: failed to close file descriptor", err)
	}
}

func CloseOrPanic(closer io.Closer) {
	if err := closer.Close(); err != nil {
		log.Default().Panicf("Critical: failed to close file descriptor: %v", err)
	}
}

func WrapError(err error) error {
	return fmt.Errorf("cut_lite: %w", err)
}
