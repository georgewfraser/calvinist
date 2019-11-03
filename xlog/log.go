package xlog

import (
	"fmt"
	"io"
	"io/ioutil"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"sync"

	"github.com/georgewfraser/hobbes/txns"
)

// Log records accepted transactions to disk, so we don't lose transactions if the program crashes.
type Log struct {
	dir  string
	tail struct {
		*sync.Mutex
		*os.File
		size int
	}
}

const maxFileSize = 10 * 1024 * 1024

// Open the transaction log in dir.
func Open(dir string) *Log {
	var xs Log
	xs.dir, _ = filepath.Abs(dir) // TODO underscore is coloring as variable
	os.MkdirAll(xs.dir, os.ModePerm)
	xs.tail.Mutex = &sync.Mutex{}
	return &xs
}

// Append a transaction to the log. The transaction isn't durable until you call Sync().
func (xs *Log) Append(x txns.Txn) int64 {
	xs.tail.Lock()
	if xs.tail.size > maxFileSize {
		xs.endFile()
	}
	if xs.tail.File == nil {
		xs.newFile(x.Number)
	}
	xs.write(x)
	xs.tail.Unlock()
	return x.Number
}

func (xs *Log) endFile() {
	xs.tail.Sync()
	xs.tail.Close()
	xs.tail.File = nil
	xs.tail.size = 0
}

func (xs *Log) newFile(since int64) {
	name := filepath.Join(xs.dir, fmt.Sprintf("%d", since))
	file, err := os.Create(name)
	if err != nil {
		panic(err)
	}
	xs.tail.File = file
}

func (xs *Log) write(x txns.Txn) {
	xs.tail.size += x.Encode(xs.tail)
}

// Sync transactions to disk, so if the program crashes, we can recover them with Scan.
func (xs *Log) Sync() {
	xs.tail.Sync()
}

// Scan a page of transactions from the log.
func (xs *Log) Scan(since, until int64) []*txns.Txn {
	var page []*txns.Txn
	for _, f := range xs.recent(since) {
		name := filepath.Join(xs.dir, f.Name())
		file, err := os.Open(name)
		if err != nil {
			panic(err)
		}
		scanFile(file, until, &page)
	}
	return page
}

func scanFile(file *os.File, until int64, page *[]*txns.Txn) {
	for {
		x, err := txns.Decode(file)
		if err == io.EOF {
			break
		}
		if err == txns.ErrCorrupt {
			log.Print("skip corrupt record in ", file.Name())
			continue
		}
		if x.Number >= until {
			break
		}
		*page = append(*page, x)
	}
}

func (xs *Log) recent(since int64) []os.FileInfo {
	files, err := ioutil.ReadDir(xs.dir)
	if err != nil {
		panic(err)
	}
	i := 0
	for i < len(files)-1 {
		nextName := files[i+1].Name()
		until, err := strconv.ParseInt(nextName, 10, 64)
		if err != nil {
			panic(err)
		}
		if until > since {
			break
		}
		i++
	}
	return files[i:]
}
