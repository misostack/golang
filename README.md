# Golang Daily

## 1. GOlang Runtime & Execution Architecture

- No virtual machine
- No bytecode
- AOT(ahead-of-time) compilation directly to OS Machine Code

![Golang Runtime and Execution Architecture](golang-runtime-architecture.png)

### Stage 1: Build Time

Go Source -> Compiler Frontend (Scanner -> Parser -> AST) -> Compiler Middle & Backend (SSA Optimization & Machine Code Generation - x86-64/ARM64) -> Static Linker ( Embeds Go RunTime & dependencies into library) -> Single Native Executable Binary (100% standalone)

### Stage 2: Runtime Execution (Directly on OS & CPU - No VM / Interpreter)

> Embedded Go RunTime

- Goroutine Scheduler: ultra-lightweight concurrency, million of Goroutines on few OS Threads
- Go Network Poller(Netpoller): asynchronous Non-blocking I/O using epoll/kqueue/IOCP
- Garbage Collector(GC): concurrent mark-and-sweep sub-millisecond pauses (<1ms)

## 2. Go Program Structure

```go
package main
fn main(){
    
}
```

## Terms

- AST : abstract syntax tree
- epoll/kqueue/IOCP: ???