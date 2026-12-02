# Boltlite - Crash-Safe LSM-Tree Key-Value Storage Engine &HTTP Service

A persistent key-value storage engine built in Go featuring a CRC32-Verified Write-Ahead Log (WAL), sorted Memtable flush to immutable ssTables, tombstone-aware multi-table compaction `net/http' JSON REST API.

## Architecture
- `wal.go` : Append-only binary log (`[CRC32 | keylan | valLen | Key | Value]`) with torn-tail crash recovery.
- `memtable.go` : In-memory key-value store with sorted SSTable disk flushes and tombstone deletion markers.
- `Compactor.go` : Multi-SSTable merge compaction preserving latest writes and purging tombstones.
- `server.go` : Concurrency-safe ('sync.RWMutex`) HTTP REST API (`GET`, `POST`, `DELETE /kv).
- 'recovery_test.go` : Automated test suite covering power-cut tail recovery, tombstone reads, and compaction precedence.

## Quick Start

Run the automated test suite

    go test -v

Start the HTTP server
  
    go run.
