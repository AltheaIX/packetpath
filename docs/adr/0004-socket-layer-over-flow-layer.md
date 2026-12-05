# 0004: Socket Layer over Flow Layer

## Context
Originally, we planned to use Flow Layer to resolve IP addresses by program name. However, Flow Layer cannot intercept packets before the "SYN" (or first-handshake packet) and only triggers after network layer send progression (Network.Send()).

## Findings
Flow Layer processing is coupled to Network Layer. We proved this by running 2 goroutines (1 Network Layer, 1 Flow Layer) and when Network Layer gets delayed, Flow Layer receives no packets while Network Layer is stalled.

## Decision
We will use Socket Layer for process-to-IP resolution instead of relying on late Flow Layer progression, backed with a Hash Map lookup with best-effort retry.

## Consequences
Pros:
- Decouple process-to-IP resolution from late Flow Layer timing

Cons:
- Data races if not properly synchronized
- Unresolved keys trigger best-effort retires, adding latency on misses (~2.2 ms in current benchmarks) and allocation overhead on lookups.