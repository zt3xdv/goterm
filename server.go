package main

import (
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"os/exec"
	"syscall"
	"unsafe"

	"github.com/creack/pty"
)

func runServer(port int, cmdArgs []string) error {
	ln, err := net.Listen("tcp", fmt.Sprintf(":%d", port))
	if err != nil {
		return err
	}
	log.Printf("listening on :%d", port)

	for {
		conn, err := ln.Accept()
		if err != nil {
			log.Printf("accept error: %v", err)
			continue
		}
		log.Printf("connection from %s", conn.RemoteAddr())
		go handleConn(conn, cmdArgs)
	}
}

func handleConn(conn net.Conn, cmdArgs []string) {
	defer conn.Close()

	cmd := exec.Command(cmdArgs[0], cmdArgs[1:]...)
	cmd.Env = append(os.Environ(), "TERM=xterm-256color")

	ptmx, err := pty.Start(cmd)
	if err != nil {
		log.Printf("pty start error: %v", err)
		return
	}
	defer ptmx.Close()

	done := make(chan struct{})

	// pty -> conn
	go func() {
		defer close(done)
		buf := make([]byte, 4096)
		for {
			n, err := ptmx.Read(buf)
			if n > 0 {
				if werr := writeFrame(conn, msgData, buf[:n]); werr != nil {
					return
				}
			}
			if err != nil {
				return
			}
		}
	}()

	// conn -> pty (with resize handling)
	go func() {
		for {
			f, err := readFrame(conn)
			if err != nil {
				if err != io.EOF {
					log.Printf("read frame error: %v", err)
				}
				cmd.Process.Signal(syscall.SIGHUP)
				return
			}
			switch f.typ {
			case msgData:
				ptmx.Write(f.payload)
			case msgResize:
				if len(f.payload) == 4 {
					cols, rows := decodeResize(f.payload)
					setPtySize(ptmx, cols, rows)
				}
			}
		}
	}()

	<-done
	cmd.Wait()
	log.Printf("session closed for %s", conn.RemoteAddr())
}

func setPtySize(f *os.File, cols, rows uint16) {
	ws := struct {
		Row, Col, Xpixel, Ypixel uint16
	}{rows, cols, 0, 0}
	syscall.Syscall(
		syscall.SYS_IOCTL,
		f.Fd(),
		uintptr(syscall.TIOCSWINSZ),
		uintptr(unsafe.Pointer(&ws)),
	)
}

func startServer(port int, shell string) error {
	return runServer(port, []string{shell})
}
