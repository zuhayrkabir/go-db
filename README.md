# Simple JSON Database in Go
A lightweight, file-based JSON storage system implemented in Go.  
Each “collection” is a directory, and each “record” is a `.json` file stored under that collection.  
This project demonstrates a clean, minimal NoSQL-style database API using only the filesystem.

---

## 🚀 Features

- **Write** JSON records  
- **Read** individual or all records  
- **Delete** records or entire collections  
- **Thread-safe** with per-collection mutexes  
- **Human-readable JSON files**  
- **Zero external database dependencies**

---

## 📁 Project Structure

```text
go-filedb/
├── main.go          # Core database implementation + examples
├── go.mod           # Go module definition
├── go.sum           # Dependency checksums
├── README.md        # Project documentation
└── .gitignore       # Git ignore rules
```

**Example** (after running `main.go`):
```text
./
└── users/
    ├── John.json
    ├── Alice.json
    ├── Bob.json
    ├── Eva.json
    ├── Charlie.json
    └── David.json
```

---

## 🔧 Installation & Running

### 1. Clone the repository

```sh
git clone https://github.com/<your-username>/golang-database.git
cd golang-database
```

### 2. Install dependencies

This project uses the lumber logger:
```sh
go get github.com/jcelliott/lumber
```

### 3. Run the program
```sh
go run main.go
```

You will see:
- Users being written into users/
- Raw JSON records printed
- Parsed Go structs printed
- The record "David" deleted and the list updated