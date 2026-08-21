# FlashKV ⚡
[![Go Version](https://img.shields.io/badge/Go-1.26+-00ADD8?style=for-the-badge&logo=go)](https://golang.org)
[![License](https://img.shields.io/badge/License-MIT-blue.svg?style=for-the-badge)](LICENSE)
[![PRs Welcome](https://img.shields.io/badge/PRs-welcome-brightgreen.svg?style=for-the-badge)](https://github.com/Hari08-dev/flashkv/pulls)
[![Architecture](https://img.shields.io/badge/Architecture-In--Memory-orange?style=for-the-badge)](https://github.com/Hari08-dev/flashkv)
**FlashKV** is a high-performance, lightweight, concurrent in-memory Key-Value store written in Go. Designed with low latency and clean modular architecture in mind, FlashKV features thread-safe data structures, non-blocking TTL key expiration routines, a real-time Pub/Sub engine, JSON snapshot persistence, and an interactive CLI client.
---
## 🌟 Key Features
- **🚀 Concurrent & Thread-Safe**: Built from the ground up using Go's `sync.RWMutex` primitives to ensure lock safety under high concurrency.
- **📦 Rich Data Types**: Full support for **Strings**, **Lists**, **Hashes**, and **Sets**.
- **⏱️ Automated TTL & Key Expiration**: Supports key-level TTLs with a hybrid passive eviction model (on access) and active background ticker sweep goroutine.
- **📢 Real-Time Pub/Sub**: Light-weight TCP event broadcasting channel system for message streaming across connected clients.
- **💾 Snapshot Persistence**: On-demand JSON snapshot export (`SAVE`) and import (`LOAD`) to disk.
- **💻 Interactive CLI Client**: Dedicated command-line interface with ANSI terminal formatting and instant command execution.
- **🔌 Zero External Dependencies**: Powered entirely by the Go Standard Library (with `google/uuid` for client connection session tracking).
---
## 🏗️ Architecture Overview
FlashKV runs as an asynchronous TCP server listening by default on port `:6379`. The internal architecture cleanly decouples connection management, command parsing, data storage, and background processing routines:
```text
               +-----------------------------------+
               |  TCP Clients / CLI Interactive    |
               +-----------------------------------+
                                 |
                                 v
               +-----------------------------------+
               |    Client Session Manager         |
               | (UUID tracking & TCP connection)  |
               +-----------------------------------+
                                 |
                                 v
               +-----------------------------------+
