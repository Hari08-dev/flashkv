package server

import (
	"bufio"
	"context"
	"errors"
	"log"
	"net"
	"os"
	"strings"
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
}

func DefaultConfig(address string) Config {
	return Config{
		Address:          address,
		SnapshotPath:     "snapshots/dump.json",
		AutoSaveInterval: 30 * time.Second,
		AutoLoad:         true,
	}
}

type Server struct {
	config    Config
	address   string
	store     *datastore.Store
	parser    *parser.Parser
	manager   *client.Manager
	autoSaver *persistence.AutoSaver
	ctx       context.Context
	cancel    context.CancelFunc
}

func NewServer(address string) *Server {
	return NewServerWithConfig(DefaultConfig(address))
}

func NewServerWithConfig(cfg Config) *Server {

	store := datastore.NewStore()

	cleaner := ttl.New(store, time.Second)

	manager := client.NewManager()

	ctx, cancel := context.WithCancel(context.Background())

	var autoSaver *persistence.AutoSaver
	if cfg.SnapshotPath != "" && cfg.AutoSaveInterval > 0 {
		autoSaver = persistence.NewAutoSaver(store, cfg.SnapshotPath, cfg.AutoSaveInterval)
	}

	go cleaner.Start()

	return &Server{
		config:    cfg,
		address:   cfg.Address,
		store:     store,
		parser:    parser.New(store),
		manager:   manager,
		autoSaver: autoSaver,
		ctx:       ctx,
		cancel:    cancel,
	}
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

	if s.autoSaver != nil {
		go s.autoSaver.Start(s.ctx)
	}

	// Start TCP listener
	listener, err := net.Listen("tcp", s.address)
	if err != nil {
		return err
	}
	defer listener.Close()

	log.Printf("Listening on %s\n", s.address)

	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Println(err)
			continue
		}

		log.Printf("New client connected: %s\n", conn.RemoteAddr())

		go s.handleConnection(conn)
	}
}

func (s *Server) handleConnection(conn net.Conn) {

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
