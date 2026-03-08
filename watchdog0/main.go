package main

import (
	"encoding/hex"
	"io"
	"log"
	"net"
	"os"
)

type packetLogger struct {
	logger *log.Logger
	prefix string
}

func (p *packetLogger) Write(b []byte) (int, error) {
	p.logger.Printf("[%s] Data from Source:\n%s", p.prefix, hex.Dump(b))
	return len(b), nil
}

func main() {
	proxyAddr := ":5000"
	dstAddr := "localhost:8000"

	logFile, err := os.OpenFile("requests.log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0666)
	if err != nil {
		log.Fatalf("Failed to open log file: %v", err)
	}
	defer logFile.Close() 

	fileLogger := log.New(logFile, "", log.LstdFlags)

	listener, err := net.Listen("tcp", proxyAddr)
	if err != nil {
		log.Fatalf("Failed to start proxy server: %v", err)
	}
	defer listener.Close()

	log.Printf("Proxy listening on %s. Forwarding to %s. Logging to proxy_requests.log", proxyAddr, dstAddr)

	for {
		clientConn, err := listener.Accept()
		if err != nil {
			log.Printf("Failed to accept connection: %v", err)
			continue
		}

		go handleConnection(clientConn, dstAddr, fileLogger)
	}
}

func handleConnection(clientConn net.Conn, dstAddr string, fileLogger *log.Logger) {
	defer clientConn.Close()

	dstConn, err := net.Dial("tcp", dstAddr)
	if err != nil {
		log.Printf("Failed to connect to destination %s: %v", dstAddr, err)
		return
	}
	defer dstConn.Close()

	reqLogger := &packetLogger{
		logger: fileLogger,
		prefix: clientConn.RemoteAddr().String(),
	}

	srcWithLogging := io.TeeReader(clientConn, reqLogger)

	errChan := make(chan error, 2)

	go func() {
		_, err := io.Copy(dstConn, srcWithLogging)
		errChan <- err
	}()

	go func() {
		_, err := io.Copy(clientConn, dstConn)
		errChan <- err
	}()

	<-errChan
}