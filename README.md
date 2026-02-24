# Zenniz Device Backend – Mini Gomaster
## Overview

This project implements a simplified backend service that simulates a Zenniz tennis device backend.

## System Capabilities

- Ingests tennis shot events in real time via gRPC
- Maintains match score and statistics
- Persists events locally for crash recovery
- Replays events on restart to rebuild state
- Synchronizes match state to a Firestore cloud emulator

The implementation focuses on resilience, deterministic state reconstruction, and clean architecture separation.

<br>
<br>

# Architecture

## High-Level Flow

```
Client (gRPC)
     ↓
IngestShot RPC
     ↓
SQLite (append-only event store)
     ↓
Domain Logic (deterministic match engine)
     ↓
In-memory Match State
     ↓
Background Sync Worker
     ↓
Firestore Emulator
```

## Components

### 1. API Layer (gRPC)
- **Location**: `api/proto/gomaster/v1/gomaster.proto` and `internal/server` and `gen/gomaster/v1`
- **RPC Methods**:
  - `IngestShot` Receives and ingest the real-time shot events
  - `GetMatchStats` Retriees current score and statistics
- **Technology**: Protocol Buffers and gRPC

### 2. Domain Layer
- **Location**: `internal/domain`
- **Responsibilities**:
  - Point calculation
  - Game transitions
  - Set transitions
  - Tie-break logic
  - Double fault handling
  - Break points detection
  - Match completion
- **Domain-Driven Server Ownership**
  - The match engine is the single source of truth for:
  - Current server
  - Tie-break serve rotation
  - Game-level serve switching
  - The server is queried from the backend state.
  - This prevents duplicated logic and guarantees deterministic behavior.
  - The domain layer is fully deterministic and unit-tested independently of persistence and transport.

### 3. Persistence Layer
- **Location**: `internal/storage`
- **Implementation**: SQLite append-only event log
- **Design**: Each `ShotEvent` stored as JSON with unique `event_id`
- **Recovery**: Events replayed on startup to rebuild state
  ```
  1. Load all match IDs
  2. Load all events per match
  3. Replay events through the domain logic
  4. Reconstruct full match state deterministically
  ```
- **Benefits**:
  - Crash resilience
  - Deterministic recovery
  - Auditability
  - Clear separation between write model and state model

### 5. Cloud Sync
- **Location**: `internal/cloudsync`
- **Function**: Background worker syncs match state every 5 seconds
- **Target**: Firestore emulator
- This models how a device backend might push state to a cloud dashboard.

<br>
<br>

# Design Decisions

## Event Sourcing

**Traditional Approach** vs **This Implementation**:
- Traditional: Store only current score
- This Project: Persist every `ShotEvent`

**Benefits**:
- Crash resilience
- Auditability
- Deterministic recovery
- Simplified consistency model

## Idempotency

```
if event_id is unique in SQLite:
  persist event
  apply domain logic
  return ACK
else:
  ignore duplicate
```

## Real-Time Processing

```
1. Persist event to SQLite
2. Apply domain logic
3. Return ACK to client
```

**Note**: In a production system, ingestion could be decoupled via a message broker (e.g., Kafka, Pub/Sub) for higher throughput.

## Firestore Emulator

- Simulates cloud synchronization
- Writes match summaries only
- Local SQLite remains source of truth

<br>
<br>

# Assumptions

- Each shot event includes: `side`, `is_in`, `is_serve`, `second_bounce_detected`, `side`, `speed`
- `is_in=false` represents failed return attempt
- Double fault logic tracks serve attempts per point
- Tie-breaks logic
- Best of 3 sets match

<br>
<br>

# How to Run

### 1. Start Firestore Emulator
```bash
make emulator
```

### 2. Start gRPC Server
```bash
export FIRESTORE_EMULATOR_HOST=localhost:8080
make run
```

### 3. Start Live Simulation
```bash
make live
```

### 4. Query Live Match State
```bash
make query_live
```

### 5. Record a few pre-determine shots
```bash
make ingest
```

### 4. Query Shots from make ingest
```bash
make query_ingest
```

### 5. Clean DB for next demo
```bash
make clean
```

### 6. Tests
```bash
make test
```

<br>
<br>

# Resilience Demonstration

Crash recovery can be verified by:
```
First terminal window
$ make emulator # Start Firestore emulator

Second terminal window
$ make run # Start server

Third terminal window
$ make live # Start the live match

Kill the server (Ctrl+C)

$ make run # Restart the server
$ make live # Resume the live match

New terminal window (Optional)
$ make query_live # Display the statistics of the live match
```

The match resumes from the exact previous state.

This demonstrates:
  - Event sourcing
  - Deterministic replay
  - State resilience

<br>
<br>

# Testing

**Run Unit Tests**:
```bash
make test
```

**Coverage**:
- Point scoring
- Game transitions
- Set transitions
- Double fault logic
- Replay determinism
- Break point detection
- Tie-break logic
- Aces detection
- Winner points detection
- Server alternance logic

<br>
<br>

# Production Improvements

- Introduce structured logging
- Containerize with Docker Compose
- Add metrics (Prometheus)
- Introduce message queue for high-throughput ingestion
- Add integration tests for replay and persistence
- Improve tennis logic (let, switch sides, foot fault, touching the net)

<br>
<br>

# Summary

This implementation prioritizes:
  - Clean layered architecture
  - Deterministic state reconstruction
  - Event sourcing for resilience
  - Idempotent ingestion
  - Domain-driven server ownership
  - Real-time processing clarity
  - Production-oriented design decisions
