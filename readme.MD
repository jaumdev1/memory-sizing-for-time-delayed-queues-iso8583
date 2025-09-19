# Memory Sizing for Time-Delayed Queues (ISO 8583)

This repo shows how to estimate RAM when you need to keep full messages (e.g., ISO 8583) in memory for a fixed retention window (e.g., 8 seconds) before dispatch. It includes a small Go program to calculate the footprint (payload + overhead).

## Goal

Compute how many messages are in-flight at any time:

- **TPS** (transactions per second)
- **Retention window** (in seconds)

Estimate RAM needed to store all of them:

- **Average message size** (bytes)
- **Overhead** (extra memory for slice headers, cap > len, copies, I/O buffers, GC, etc.)

> **Rule of thumb (Go):** When you store the entire payload in `[]byte`, plan **+20% to +50% overhead**.
> With streaming (process in 4–16 KiB chunks), per-message overhead drops dramatically because you don’t keep the whole payload in the heap.

---

## Model & Formulas

### In-flight messages

```text
in_flight = TPS × retention_s
```

### Payload bytes (no overhead)

```text
payload_bytes = in_flight × avg_msg_bytes
```

### Total bytes with overhead

```text
total_bytes = payload_bytes × (1 + overhead)
```

### Unit conversions

- 1 KiB = 1024 bytes
- 1 MiB = 1,048,576 bytes

### Production Notes: Keeping RAM Low

Stream instead of ReadAll: move bytes in 4–16 KiB chunks (io.CopyBuffer) so you don’t keep full messages in the heap.

Avoid text expansions: HEX doubles size; Base64 adds ~33%. Prefer binary/BCD.

Bound per-Pod concurrency (semaphore) so concurrency × buffer fits the Pod memory limit.

Store only pointers + metadata (e.g., payload in S3, delete on delivery).

Tune Go GC: set GOMEMLIMIT to ~70–80% of the Pod’s memory limit.