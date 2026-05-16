package udp

import (
	"fmt"
	"net"
	"sync"
	"udp-recorder/internal/config"
	"udp-recorder/internal/storage"
)

type UDPServer struct {
	storage   *storage.StorageManager
	relayAddr *net.UDPAddr
	relayMu   sync.RWMutex
	conn6011  *net.UDPConn
	conn6012  *net.UDPConn
}

func NewUDPServer(sm *storage.StorageManager) *UDPServer {
	return &UDPServer{
		storage: sm,
	}
}

func (s *UDPServer) Start() error {
	cfg := config.GetConfig()

	// 6011 Listener
	addr6011, err := net.ResolveUDPAddr("udp", fmt.Sprintf(":%d", cfg.UDP6011Port))
	if err != nil {
		return err
	}
	s.conn6011, err = net.ListenUDP("udp", addr6011)
	if err != nil {
		return err
	}

	// 6012 Listener
	addr6012, err := net.ResolveUDPAddr("udp", fmt.Sprintf(":%d", cfg.UDP6012Port))
	if err != nil {
		return err
	}
	s.conn6012, err = net.ListenUDP("udp", addr6012)
	if err != nil {
		s.conn6011.Close()
		return err
	}

	go s.listen6011()
	go s.listen6012()

	return nil
}

func (s *UDPServer) listen6011() {
	buf := make([]byte, 65535)
	for {
		n, remoteAddr, err := s.conn6011.ReadFromUDP(buf)
		if err != nil {
			fmt.Printf("Error reading from 6011: %v\n", err)
			return
		}

		data := make([]byte, n)
		copy(data, buf[:n])

		// Save to storage
		ip := remoteAddr.IP.String()
		if err := s.storage.Write(ip, data); err != nil {
			fmt.Printf("Error writing to storage: %v\n", err)
		}

		// Relay to 6012 destination
		s.relayMu.RLock()
		target := s.relayAddr
		s.relayMu.RUnlock()

		if target != nil {
			_, err := s.conn6012.WriteToUDP(data, target)
			if err != nil {
				fmt.Printf("Error relaying data: %v\n", err)
			}
		}
	}
}

func (s *UDPServer) listen6012() {
	buf := make([]byte, 1024)
	for {
		_, remoteAddr, err := s.conn6012.ReadFromUDP(buf)
		if err != nil {
			fmt.Printf("Error reading from 6012: %v\n", err)
			return
		}

		// Update relay target
		s.relayMu.Lock()
		s.relayAddr = remoteAddr
		s.relayMu.Unlock()
		fmt.Printf("Updated relay target to %s\n", remoteAddr.String())
	}
}

func (s *UDPServer) Stop() {
	if s.conn6011 != nil {
		s.conn6011.Close()
	}
	if s.conn6012 != nil {
		s.conn6012.Close()
	}
}
