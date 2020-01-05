package xlog

import (
	"fmt"
	"io"
	"io/ioutil"
	"log"
	"math"
	"os"
	"path/filepath"
	"strconv"

	"github.com/georgewfraser/calvinist/txns"
)

// Log records accepted transactions to disk, so we don't lose transactions if the program crashes.
type Log struct {
	dir  string
	tail struct {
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
	return &xs
}

// Append a transaction to the log. The transaction isn't durable until you call Sync().
func (xs *Log) Append(x *txns.Txn) {
	if xs.tail.size > maxFileSize {
		xs.endFile()
	}
	if xs.tail.File == nil {
		xs.newFile(x.Number)
	}
	xs.write(x)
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

func (xs *Log) write(x *txns.Txn) {
	xs.tail.size += x.Encode(xs.tail.File)
}

// Sync transactions to disk, so if the program crashes, we can recover them with Scan.
func (xs *Log) Sync() {
	xs.tail.Sync()
}

// Scan a page of transactions from the log.
func (xs *Log) Scan(since, until int64) []*txns.Txn {
	var page []*txns.Txn
	for _, f := range xs.filesIncluding(since, until) {
		name := filepath.Join(xs.dir, f.Name())
		file, err := os.Open(name)
		if err != nil {
			panic(err)
		}
		scanFile(file, since, until, &page)
		file.Close()
	}
	return page
}

func scanFile(file *os.File, since, until int64, page *[]*txns.Txn) {
	for {
		x, err := txns.Decode(file)
		if err == io.EOF {
			break
		}
		if err == txns.ErrCorrupt {
			log.Print("skip corrupt record in ", file.Name())
			continue
		}
		if x.Number < since {
			continue
		}
		if until <= x.Number {
			break
		}
		*page = append(*page, x)
	}
}

func (xs *Log) filesIncluding(since, until int64) []os.FileInfo {
	var result []os.FileInfo
	files, err := ioutil.ReadDir(xs.dir)
	if err != nil {
		panic(err)
	}
	for i := 0; i < len(files); i++ {
		fileSince := parseFileName(files[i])
		fileUntil := int64(math.MaxInt64)
		if i+1 < len(files) {
			fileUntil = parseFileName(files[i+1])
		}
		if since <= fileUntil && fileSince <= until {
			result = append(result, files[i])
		}
	}
	return result
}

func parseFileName(f os.FileInfo) int64 {
	n, err := strconv.ParseInt(f.Name(), 10, 64)
	if err != nil {
		panic(err)
	}
	return n
}
