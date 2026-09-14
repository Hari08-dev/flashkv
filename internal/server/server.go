package server

import (
	"bufio"
	"context"
	"errors"
	"log"
	"net"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/Hari08-dev/flashkv/internal/client"
	"github.com/Hari08-dev/flashkv/internal/datastore"
	"github.com/Hari08-dev/flashkv/internal/parser"
	"github.com/Hari08-dev/flashkv/internal/persistence"
	"github.com/Hari08-dev/flashkv/internal/ttl"
)

type Config struct {
	Address          string
	SnapshotPath     string
	AutoSaveInterval time.Duration
	AutoLoad         bool
	MaxKeys          int
}

func DefaultConfig(address string) Config {
	return Config{
		Address:          address,
		SnapshotPath:     "snapshots/dump.json",
		AutoSaveInterval: 30 * time.Second,
		AutoLoad:         true,
		MaxKeys:          0,
	}
}

type Server struct {
	config    Config
	address   string
	store     *datastore.Store
	parser    *parser.Parser
	manager   *client.Manager
	cleaner   *ttl.Cleaner
	autoSaver *persistence.AutoSaver

	mu       sync.Mutex
	listener net.Listener
	wg       sync.WaitGroup
	ctx      context.Context
	cancel   context.CancelFunc
	stopOnce sync.Once
}

func NewServer(address string) *Server {
	return NewServerWithConfig(DefaultConfig(address))
}

func NewServerWithConfig(cfg Config) *Server {

	store := datastore.NewStoreWithMaxKeys(cfg.MaxKeys)

	cleaner := ttl.New(store, time.Second)

	manager := client.NewManager()

	ctx, cancel := context.WithCancel(context.Background())

	var autoSaver *persistence.AutoSaver
	if cfg.SnapshotPath != "" && cfg.AutoSaveInterval > 0 {
		autoSaver = persistence.NewAutoSaver(store, cfg.SnapshotPath, cfg.AutoSaveInterval)
	}

	return &Server{
		config:    cfg,
		address:   cfg.Address,
		store:     store,
		parser:    parser.New(store),
		manager:   manager,
		cleaner:   cleaner,
		autoSaver: autoSaver,
		ctx:       ctx,
		cancel:    cancel,
	}
}

func (s *Server) Addr() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.listener != nil {
		return s.listener.Addr().String()
	}
	return s.address
}

func (s *Server) Start() error {

	if s.config.AutoLoad && s.config.SnapshotPath != "" {
		if err := persistence.Load(s.config.SnapshotPath, s.store); err != nil {
			if errors.Is(err, os.ErrNotExist) {
				log.Printf("No snapshot found at %s, starting with empty store\n", s.config.SnapshotPath)
			} else {
				log.Printf("Failed to load snapshot from %s: %v\n", s.config.SnapshotPath, err)
			}
		} else {
			log.Printf("Loaded snapshot from %s\n", s.config.SnapshotPath)
		}
	}

	go s.cleaner.StartContext(s.ctx)

	if s.autoSaver != nil {
		go s.autoSaver.Start(s.ctx)
	}

	// Start TCP listener
	listener, err := net.Listen("tcp", s.address)
	if err != nil {
		return err
	}

	s.mu.Lock()
	s.listener = listener
	s.mu.Unlock()

	log.Printf("Listening on %s\n", listener.Addr().String())

	for {
		conn, err := listener.Accept()
		if err != nil {
			if errors.Is(err, net.ErrClosed) || s.ctx.Err() != nil {
				return nil
			}
			log.Println(err)
			continue
		}

		log.Printf("New client connected: %s\n", conn.RemoteAddr())

		s.wg.Add(1)
		go s.handleConnection(conn)
	}
}

func (s *Server) Shutdown() error {
	var saveErr error

	s.stopOnce.Do(func() {
		log.Println("Shutting down FlashKV server...")

		s.cancel()

		s.mu.Lock()
		if s.listener != nil {
			_ = s.listener.Close()
		}
		s.mu.Unlock()

		s.manager.CloseAll()

		s.wg.Wait()

		if s.config.SnapshotPath != "" {
			if err := persistence.Save(s.config.SnapshotPath, s.store); err != nil {
				log.Printf("Failed to save snapshot on shutdown: %v\n", err)
				saveErr = err
			} else {
				log.Printf("Saved snapshot to %s on shutdown\n", s.config.SnapshotPath)
			}
		}

		log.Println("FlashKV server stopped cleanly")
	})

	return saveErr
}

func (s *Server) handleConnection(conn net.Conn) {
	defer s.wg.Done()

	client := client.New(conn)

	s.manager.Add(client)

	defer func() {
		s.parser.PubSub().UnsubscribeAll(client)
		s.manager.Remove(client.ID)
		conn.Close()
		log.Printf("Client disconnected: %s\n", client.ID)
	}()

	reader := bufio.NewReader(conn)

	for {

		// Read command
		command, err := reader.ReadString('\n')
		if err != nil {
			return
		}

		command = strings.TrimSpace(command)

		if command == "" {
			continue
		}

		log.Printf("[%s] %s\n", client.ID, command)

		// Execute command
		s.parser.Execute(client, command)
	}
}
