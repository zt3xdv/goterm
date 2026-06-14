package main

import (
	"fmt"
	"io"
	"net"
	"os"
	"os/signal"
	"syscall"

	"golang.org/x/term"
)

func runClient(addr string) error {
	conn, err := net.Dial("tcp", addr)
	if err != nil {
		return fmt.Errorf("connect failed: %w", err)
	}
	defer conn.Close()

	oldState, err := term.MakeRaw(int(os.Stdin.Fd()))
	if err != nil {
		return fmt.Errorf("raw mode failed: %w", err)
	}
	defer term.Restore(int(os.Stdin.Fd()), oldState)

	sendCurrentSize(conn)

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGWINCH)
	go func() {
		for range sigCh {
			sendCurrentSize(conn)
		}
	}()

	done := make(chan struct{})

	// conn -> stdout
	go func() {
		defer close(done)
		for {
			f, err := readFrame(conn)
			if err != nil {
				return
			}
			if f.typ == msgData {
				os.Stdout.Write(f.payload)
			}
		}
	}()

	// stdin -> conn
	go func() {
		buf := make([]byte, 1024)
		for {
			n, err := os.Stdin.Read(buf)
			if n > 0 {
				if werr := writeFrame(conn, msgData, buf[:n]); werr != nil {
					return
				}
			}
			if err != nil {
				if err != io.EOF {
					return
				}
				return
			}
		}
	}()

	<-done
	return nil
}

func sendCurrentSize(conn net.Conn) {
	w, h, err := term.GetSize(int(os.Stdout.Fd()))
	if err != nil {
		return
	}
	writeFrame(conn, msgResize, encodeResize(uint16(w), uint16(h)))
}
