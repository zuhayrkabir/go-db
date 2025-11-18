package main

import (
    "encoding/json"
    "fmt"
    "io/ioutil"
    "os"
    "path/filepath"
    "sync"

    "github.com/jcelliott/lumber"
)

const Version = "1.0.1"

// Logger interface used for logging
type Logger interface {
    Fatal(string, ...interface{})
    Error(string, ...interface{})
    Warn(string, ...interface{})
    Info(string, ...interface{})
    Debug(string, ...interface{})
    Trace(string, ...interface{})
}

// Driver is a simple file-based JSON “database”
type Driver struct {
    mutex   sync.Mutex
    mutexes map[string]*sync.Mutex
    dir     string
    log     Logger
}

// Options for creating a Driver
type Options struct {
    Logger Logger
}

// New creates a new Driver or opens an existing directory
func New(dir string, options *Options) (*Driver, error) {
    dir = filepath.Clean(dir)

    opts := Options{}
    if options != nil {
        opts = *options
    }

    if opts.Logger == nil {
        opts.Logger = lumber.NewConsoleLogger(lumber.INFO)
    }

    d := &Driver{
        dir:     dir,
        mutexes: make(map[string]*sync.Mutex),
        log:     opts.Logger,
    }

    if _, err := os.Stat(dir); err == nil {
        opts.Logger.Debug("Using '%s' (database already exists)\n", dir)
        return d, nil
    }

    opts.Logger.Debug("Creating database at '%s'...\n", dir)
    if err := os.MkdirAll(dir, 0755); err != nil {
        return nil, err
    }

    return d, nil
}

// Write saves a resource as JSON under collection/resource.json
func (d *Driver) Write(collection, resource string, v interface{}) error {
    if collection == "" {
        return fmt.Errorf("missing collection - no place to save record")
    }
    if resource == "" {
        return fmt.Errorf("missing resource - no record name to save")
    }

    mutex := d.getOrCreateMutex(collection)
    mutex.Lock()
    defer mutex.Unlock()

    dir := filepath.Join(d.dir, collection)
    fnlPath := filepath.Join(dir, resource+".json")
    tmpPath := fnlPath + ".tmp"

    if err := os.MkdirAll(dir, 0755); err != nil {
        return err
    }

    b, err := json.MarshalIndent(v, "", "\t")
    if err != nil {
        return err
    }
    b = append(b, '\n')

    if err := ioutil.WriteFile(tmpPath, b, 0644); err != nil {
        return err
    }

    return os.Rename(tmpPath, fnlPath)
}

// Read loads a single record into v
func (d *Driver) Read(collection, resource string, v interface{}) error {
    if collection == "" {
        return fmt.Errorf("missing collection - no place to read record from")
    }
    if resource == "" {
        return fmt.Errorf("missing resource - no record to read")
    }

    record := filepath.Join(d.dir, collection, resource)

    if _, err := stat(record); err != nil {
        return err
    }

    b, err := ioutil.ReadFile(record + ".json")
    if err != nil {
        return err
    }

    // v is expected to be a pointer; pass it directly
    return json.Unmarshal(b, v)
}

// ReadAll returns all records (raw JSON strings) in a collection
func (d *Driver) ReadAll(collection string) ([]string, error) {
    if collection == "" {
        return nil, fmt.Errorf("missing collection - no place to read records from")
    }

    dir := filepath.Join(d.dir, collection)

    if _, err := stat(dir); err != nil {
        return nil, err
    }

    files, err := ioutil.ReadDir(dir)
    if err != nil {
        return nil, err
    }

    var records []string
    for _, file := range files {
        b, err := ioutil.ReadFile(filepath.Join(dir, file.Name()))
        if err != nil {
            return nil, err
        }
        records = append(records, string(b))
    }

    return records, nil
}

// Delete removes a single record or a full collection
func (d *Driver) Delete(collection, resource string) error {
    // if resource is empty, treat it as deleting the whole collection
    path := filepath.Join(d.dir, collection)
    if resource != "" {
        path = filepath.Join(path, resource)
    }

    mutex := d.getOrCreateMutex(collection)
    mutex.Lock()
    defer mutex.Unlock()

    fi, err := stat(path)
    if err != nil || fi == nil {
        return fmt.Errorf("unable to find record/collection to delete at %v", path)
    }

    if fi.IsDir() {
        return os.RemoveAll(path)
    }

    return os.Remove(path + ".json")
}

// getOrCreateMutex returns the per-collection mutex
func (d *Driver) getOrCreateMutex(collection string) *sync.Mutex {
    d.mutex.Lock()
    defer d.mutex.Unlock()

    m, ok := d.mutexes[collection]
    if !ok {
        m = &sync.Mutex{}
        d.mutexes[collection] = m
    }
    return m
}

// stat tries path, then path + ".json"
func stat(path string) (fi os.FileInfo, err error) {
    if fi, err = os.Stat(path); os.IsNotExist(err) {
        fi, err = os.Stat(path + ".json")
    }
    return
}

type Address struct {
    City    string
    State   string
    Country string
    Pincode json.Number
}

type User struct {
    Name    string
    Age     json.Number
    Contact string
    Company string
    Address Address
}

func main() {
    dir := "./" // or "./data" if you want a dedicated folder

    db, err := New(dir, nil)
    if err != nil {
        fmt.Println("Error creating DB:", err)
        return
    }

    employees := []User{
        {"John", "23", "1234567890", "Google", Address{"New York", "NY", "USA", "10001"}},
        {"Alice", "30", "0987654321", "Microsoft", Address{"Seattle", "WA", "USA", "98101"}},
        {"Bob", "28", "5555555555", "Amazon", Address{"San Francisco", "CA", "USA", "94101"}},
        {"Eva", "35", "4444444444", "Facebook", Address{"Menlo Park", "CA", "USA", "94025"}},
        {"Charlie", "32", "3333333333", "Apple", Address{"Cupertino", "CA", "USA", "95014"}},
        {"David", "29", "2222222222", "Netflix", Address{"Los Gatos", "CA", "USA", "95032"}},
    }

    for _, value := range employees {
        if err := db.Write("users", value.Name, value); err != nil {
            fmt.Println("Error writing record:", err)
        }
    }

    records, err := db.ReadAll("users")
    if err != nil {
        fmt.Println("Error reading records:", err)
        os.Exit(1)
    }
    fmt.Println("All Records:", records)

    var allUsers []User
    for _, f := range records {
        var employeeFound User
        if err := json.Unmarshal([]byte(f), &employeeFound); err != nil {
            fmt.Println("Error:", err)
            continue
        }
        allUsers = append(allUsers, employeeFound)
    }
    fmt.Println("All Users Struct:", allUsers)


	fmt.Println("All Users Struct:", allUsers)

    // DELETE A SINGLE RECORD
    fmt.Println("\n--- Testing Delete ---")
    if err := db.Delete("users", "David"); err != nil {
        fmt.Println("Error deleting David:", err)
    } else {
        fmt.Println("Successfully deleted David")
    }

    // Read again to verify deletion
    records, err = db.ReadAll("users")
    if err != nil {
        fmt.Println("Error reading records after deletion:", err)
        return
    }
    
    var remainingUsers []User
    for _, f := range records {
        var employeeFound User
        if err := json.Unmarshal([]byte(f), &employeeFound); err != nil {
            fmt.Println("Error:", err)
            continue
        }
        remainingUsers = append(remainingUsers, employeeFound)
    }
    fmt.Println("Remaining Users After Deletion:", remainingUsers)


}
