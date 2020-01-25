package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"
)

func main() {
	files := []string{
		"testdb/load_departments.dump",
		"testdb/load_dept_emp.dump",
		"testdb/load_dept_manager.dump",
		"testdb/load_employees.dump",
		"testdb/load_salaries1.dump",
		"testdb/load_salaries2.dump",
		"testdb/load_salaries3.dump",
		"testdb/load_titles.dump",
	}
	for _, f := range files {
		split(f)
	}
}

func split(f string) {
	file, _ := os.Open(f)
	defer file.Close()
	reader, header := openFile(file)
	fileCount, lineCount := 0, 0
	writer := newSplit(f, fileCount, header)
	defer writer.Flush()
	for {
		line, _, err := reader.ReadLine()
		if err == io.EOF {
			return
		}
		lineCount++
		if lineCount == 10000 {
			writeLastLine(writer, string(line))
			fileCount++
			lineCount = 0
			writer.Flush()
			writer = newSplit(f, fileCount, header)
		} else {
			writer.Write(line)
			writer.WriteRune('\n')
		}
	}
}

func openFile(file *os.File) (reader *bufio.Reader, header string) {
	reader = bufio.NewReader(file)
	line, _, _ := reader.ReadLine()
	header = string(line)
	return
}

func writeLastLine(writer *bufio.Writer, line string) {
	line = line[:strings.LastIndex(line, ",")]
	line = line + ";"
	writer.WriteString(line)
	writer.WriteRune('\n')
}

func newSplit(f string, fileCount int, header string) *bufio.Writer {
	name := fmt.Sprintf("%s.%d.dump", f[:len(f)-len(".dump")], fileCount)
	file, _ := os.OpenFile(name, os.O_RDWR|os.O_CREATE|os.O_TRUNC, 0666)
	writer := bufio.NewWriter(file)
	writer.WriteString(header)
	writer.WriteRune('\n')
	return writer
}
