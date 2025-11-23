# **🦍 gorilla Programming Language**

*A compiled, concurrent, Monkey-inspired language that generates real machine code — written in Go.*

![build](https://img.shields.io/badge/build-passing-brightgreen)
![lang](https://img.shields.io/badge/language-Go-blue)
![license](https://img.shields.io/badge/license-MIT-lightgrey)

---

## **📌 Overview**

**gorilla** is a small, fast, and expressive systems programming language inspired by the *Monkey* language — but extended far beyond it.

Unlike Monkey’s interpreter-based approach, **gorilla is a real compiler**:

* No bytecode
* No virtual machine
* No interpreter

gorilla compiles `.ri` source files into **x86-64 assembly** and then into **native machine code** (ELF/Mach-O), allowing programs to run at full native speed.

gorilla also ships with **native concurrency**, modeled after Go’s lightweight goroutines and channel-based communication — but implemented at the compiler/code generation level.

It is designed for learning, experimentation, and as a serious example of building a modern compiled language from scratch in Go.

---

## **✨ Key Features**

* **🟦 Monkey-style syntax** but extended and statically typed
* **⚙️ Real compiler** → Assembly → Machine Code → Executable
* **🚀 Zero-VM execution**: emits native binaries
* **🧵 Built-in concurrency primitives**

  * gorilla-routines (`spawn`)
  * channels (`chan`)
  * scheduler implemented at the runtime layer
* **🛠 Written completely in Go**
* **📦 Minimal standard library** (I/O, math, concurrency runtime)
* **🔍 Static type checking**
* **🧪 Large test suite**

---

## **🧩 Architecture**

```
             Source Code (.ri)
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

## **🧵 gorilla Concurrency Example**

```gorilla
let ch = chan int;

spawn fn (ch chan int) {
    ch <- 42;
};

let value = <-ch;
print(value);    # Output: 42
```

Concurrency features include:

* `spawn fn(){ ... }` — lightweight goroutines (“gorilla-routines”)
* `chan T` — typed channels
* `<-` send/receive syntax
* Cooperative scheduler + runtime stack management

---

## **💡 Example Program**

**`main.ri`**

```gorilla
let add = fn(a: int, b: int): int {
    return a + b;
};

let result = add(10, 32);
print(result);
```

Compile:

```bash
gorilla build main.ri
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

Install gorilla:

```bash
go install github.com/tdadadavid/gorilla@latest
```

---

## **📁 Project Structure**

```
gorilla/
 ├── cmd/
 │    └── gorilla/          # CLI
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
