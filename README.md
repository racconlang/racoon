# **🦝 racoon**

*A compiled, concurrent, Monkey-inspired language that generates real machine code — written in Go.*

![build](https://img.shields.io/badge/build-passing-brightgreen)
![lang](https://img.shields.io/badge/language-Go-blue)
![license](https://img.shields.io/badge/license-MIT-lightgrey)

---

## **📌 Overview**

**racoon** is a small, fast, and expressive systems programming language inspired by the *Monkey* language — but extended far beyond it.

Unlike Monkey’s interpreter-based approach, **racoon is a real compiler**:

* No bytecode
* No virtual machine
* No interpreter

racoon compiles `.ra` source files into **x86-64 assembly** and then into **native machine code** (ELF/Mach-O), allowing programs to run at full native speed.

racoon also ships with **native concurrency**, modeled after Go’s lightweight goroutines and channel-based communication — but implemented at the compiler/code generation level.

It is designed for learning, experimentation, and as a serious example of building a modern compiled language from scratch in Go.

---

## **✨ Key Features**

* **🟦 Monkey-style syntax** but extended and statically typed
* **⚙️ Real compiler** → Assembly → Machine Code → Executable
* **🚀 Zero-VM execution**: emits native binaries
* **🧵 Built-in concurrency primitives**

  * racoon-routines (`spawn`)
  * channels (`chan`)
  * scheduler implemented at the runtime layer
* **🛠 Written completely in Go**
* **📦 Minimal standard library** (I/O, math, concurrency runtime)
* **🔍 Static type checking**
* **🧪 Large test suite**

---

## **🧩 Architecture**

```
             Source Code (.ra)
                    |
                  Lexer
                    |
                  Tokens
                    |
                  Parser
                    |
          Abstract Syntax Tree (AST)
                    |
             Semantic Analyzer
                    |
            Intermediate IR (RIR)
                    |
       ┌────────── Code Generator ──────────┐
       |                                      |
   x86-64 Assembly                        Concurrency runtime
       |                                      |
     NASM/GAS                              Scheduler, stacks,
       |                                  channels, context swap
   Machine Code (ELF / Mach-O)
                    |
              Native Executable
```

---

## **🧵 racoon Concurrency Example**

```racoon
let ch = chan int;

scamper fn (ch chan int) {
    ch <- 42;
};

let value = <-ch;
print(value);    # Output: 42
```

Concurrency features include:

* `scamper fn(){ ... }` — lightweight goroutines (“racoon-routines”)
* `chan T` — typed channels
* `<-` send/receive syntax
* Cooperative scheduler + runtime stack management

---

## **💡 Example Program**

**`main.ra`**

```racoon
let add = fn(a: int, b: int): int {
    return a + b;
};

let result = add(10, 32);
print(result);
```

Compile:

```bash
racoon build main.ra
```

Run:

```bash
./main
# Output: 42
```

---

## **⚡ Installation**

### **Requirements**

* Go **1.22+**
* `nasm` installed
* Linux or macOS (Windows backend coming later)

Install racoon:

```bash
go install github.com/racoonlang/racoon@latest
```

---

## **📁 Project Structure**

```
racoon/
 ├── cmd/
 │    └── racoon/          # CLI
 ├── lexer/               # Tokenizer
 ├── parser/              # Pratt parser
 ├── ast/                 # AST definitions
 ├── types/               # Type system
 ├── rir/                 # Intermediate representation
 ├── token/               # keywords definition
 ├── codegen/             # Assembly emitter
 ├── runtime/             # Concurrency scheduler, stacks, channels
 ├── emitter/             # ELF/Mach-O writer
 └──  examples/
```

---

## **🧬 Language Specification (v0.1)**

### **Types**

* `int`
* `bool`
* `string`
* `fn`
* `array`, `map`
* `chan T` (concurrency)

### **Control Structures**

* `if / else`
* `return`
* `let` bindings
* `spawn` — create concurrent routine
* `<-` receive
* `ch <- val` send

### **Functions**

* First-class
* Closures
* Static typing

### **Concurrency Model**

* Go-style goroutines
* M:N scheduler
* Lock-free channels
* Stack growth triggered by runtime

---

## **🧪 Testing**

Run all tests:

```bash
go test ./...
```

Includes tests for:

* Lexer
* Parser
* AST correctness
* Type checker
* Codegen snapshots
* End-to-end compiled binary tests

---

## **🗺 Roadmap**

### **v0.2**

* Channel select statement
* Deadlock detection
* Better register allocator

### **v0.3**

* Escape analysis
* Inline functions
* Faster scheduler

### **v1.0**

* Modules/packages
* Full standard library
* FFI support (C/Go interop)

---

## **🤝 Contributing**

1. Fork the repo
2. Create a feature branch
3. Use clear commit messages
4. Submit a pull request

---

## **📜 License**

MIT License — do anything, but keep the copyright.

---

## **🙏 Acknowledgements**

Built with inspiration from:

* *Writing a Compiler in Go* — Thorsten Ball
* Go's scheduler and runtime design

---

* [Programming Language Resources](https://bernsteinbear.com/pl-resources/)
* [Why is a Compiler](https://chisophugis.github.io/2026/01/04/compiler-engineering-in-practice-part-2-why-is-a-compiler.html)
* [Braw](https://github.com/maxnut/braw)
* [Practical Compiler Development using Java](https://compilerprogramming.github.io/prelim-impl-lang.html)
* [Writing a compiler in C/C++](https://www.youtube.com/watch?v=vrRXIQDCCEk)
* [TinyGO](https://github.com/tinygo-org/tinygo/tree/release)
* [Liveness Analysis and Interference Graph](https://www.youtube.com/watch?v=eeXk_ec1n6g&list=PLmG_3qmc10qQKLgP2H_d2BHHzD3RQWBE_&index=9)
* [Register Allocation and Graph Coloring](https://www.youtube.com/watch?v=eWp_-XCwN1A&list=PLmG_3qmc10qQKLgP2H_d2BHHzD3RQWBE_&index=10)
* [Compiler Optimization Techniques](https://www.clear.rice.edu/comp512/Lectures/07Lab-Taxonomy.pdf)
* [How to contribute to LLVM](https://developers.redhat.com/articles/2022/12/20/how-contribute-llvm#)
* [TangoLLVM and Golang - ByteDance](https://llvm.org/devmtg/2025-10/slides/quick_talks/gu.pdf)
* [Toy Compiler in LLVM and Go](https://ketansingh.me/posts/toy-compiler-with-llvm-and-go/)
* [Introduction to LLVM IR](https://www.youtube.com/watch?v=CDKuH7SIgdM)
* [Advanced LLVM Topics](https://www.youtube.com/watch?v=XK9xG4IGBeU&list=PLxNPSjHT5qvvfORx__OYrXM6pUK8aR8j0&index=1)
* [Writing LLVM Optimizations](https://www.youtube.com/watch?v=MagR2KY8MQI)
* [SSA Compiler Design](https://pfalcon.github.io/ssabook/latest/book.pdf)
* [Alex Aiken - Youtube](https://www.youtube.com/playlist?list=PLEAYkSg4uSQ3yc_zf_f1GOxl5CZo0LVBb)

---

## **🤝 Compiler Jobs**
1. [Github Repo](https://github.com/mgaudet/CompilerJobs)
