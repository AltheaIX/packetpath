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
BenchmarkForward_Outbound_Unknown_RealSend
BenchmarkForward_Outbound_Unknown_RealSend-16    	     538	   2225971 ns/op	   0.03 MB/s	      37 B/op	       2 allocs/op
BenchmarkForward_Outbound_Unknown_NoopSend
BenchmarkForward_Outbound_Unknown_NoopSend-16    	     556	   2158396 ns/op	   0.03 MB/s	      37 B/op	       2 allocs/op
BenchmarkForward_Outbound_Known_RealSend
BenchmarkForward_Outbound_Known_RealSend-16      	   41179	     27352 ns/op	   2.05 MB/s	     248 B/op	       8 allocs/op
BenchmarkForward_Outbound_Known_NoopSend
BenchmarkForward_Outbound_Known_NoopSend-16      	 1612389	       756.0 ns/op	  74.08 MB/s	     248 B/op	       8 allocs/op
PASS
```

Notes: Unknown is slower because ResolveProgramName(key) will do retry 5 times before returning 'unknown'.