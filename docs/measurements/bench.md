# Benchmark

## Outbound Hotpath

### Architecture
```mermaid
flowchart LR
    M["Main"] --> SF["forwarder.StartForwarder"]
    SF --> F["forwarder.forward"]
    F --> PO["forwarder.processOutbound"]

    PO --> RPN["ResolveProgramName(key)"]
    RPN --> MAP[("SocketProgramMap\n(sync.Map)")]
    RPN -. "miss (up to 5x)\ntime.Sleep(200ns)" .-> RPN
    RPN -->|"name / 'unknown'"| PO

    PO --> WS["WinDivert Send"]
```

### Result
```shell
goos: windows
goarch: amd64
pkg: packetpath/internal/forwarder
cpu: AMD Ryzen 7 5700X 8-Core Processor             
BenchmarkForward_Outbound_Unknown
BenchmarkForward_Outbound_Unknown-16    	     529	   2227764 ns/op	   0.02 MB/s	      37 B/op	       2 allocs/op
BenchmarkForward_Outbound_Known
BenchmarkForward_Outbound_Known-16      	   41764	     26094 ns/op	   1.99 MB/s	     248 B/op	       8 allocs/op
PASS
```

Notes: Unknown is slower because ResolveProgramName(key) will do retry 5 times before returning 'unknown'.