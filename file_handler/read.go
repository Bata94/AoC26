package filehandler

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

// File wraps an open file with a buffered reader.
// Close must be called after the reader is no longer needed.
type File struct {
	*bufio.Reader
	file *os.File
}

// Open opens the file at p for reading.
func Open(p string) (*File, error) {
	file, err := os.Open(p)
	if err != nil {
		return nil, err
	}

	return &File{
		Reader: bufio.NewReader(file),
		file:   file,
	}, nil
}

// Close closes the underlying file.
func (f *File) Close() error {
	if f == nil || f.file == nil {
		return nil
	}

	err := f.file.Close()
	f.file = nil

	return err
}

// ReadFile opens the file at p for reading and panics on error.
// The caller is responsible for closing the returned File.
func ReadFile(p string) *File {
	f, err := Open(p)
	if err != nil {
		panic(err)
	}

	return f
}

// ForEachLine calls fn for every line in the file at p.
// Line endings (\n or \r\n) are stripped, and a final line without a
// trailing newline is passed to fn. Iteration stops at the first error.
func ForEachLine(p string, fn func(line string) error) error {
	f, err := Open(p)
	if err != nil {
		return err
	}
	defer f.Close()

	for {
		line, readErr := f.ReadString('\n')
		if len(line) > 0 {
			line = strings.TrimSuffix(line, "\n")
			line = strings.TrimSuffix(line, "\r")

			if err := fn(line); err != nil {
				return err
			}
		}

		if errors.Is(readErr, io.EOF) {
			return nil
		}
		if readErr != nil {
			return readErr
		}
	}
}

// ReadLines reads all lines from the file at p.
// Line endings are stripped and a missing final newline is supported.
func ReadLines(p string) ([]string, error) {
	var lines []string

	err := ForEachLine(p, func(line string) error {
		lines = append(lines, line)
		return nil
	})
	if err != nil {
		return nil, err
	}

	return lines, nil
}

// MustReadLines reads all lines from the file at p and panics on error.
func MustReadLines(p string) []string {
	lines, err := ReadLines(p)
	if err != nil {
		panic(err)
	}

	return lines
}

// ReadInts reads one integer per line from the file at p.
// Blank lines are skipped, and parse errors include the line number.
func ReadInts(p string) ([]int, error) {
	var nums []int
	lineNo := 0

	err := ForEachLine(p, func(line string) error {
		lineNo++

		line = strings.TrimSpace(line)
		if line == "" {
			return nil
		}

		n, err := strconv.Atoi(line)
		if err != nil {
			return fmt.Errorf("%s:%d: %w", p, lineNo, err)
		}

		nums = append(nums, n)
		return nil
	})
	if err != nil {
		return nil, err
	}

	return nums, nil
}

// MustReadInts reads one integer per line from the file at p and panics on error.
func MustReadInts(p string) []int {
	nums, err := ReadInts(p)
	if err != nil {
		panic(err)
	}

	return nums
}

// ReadGroups reads blank-line-separated groups of non-empty lines from the file at p.
// Leading and trailing blank lines are ignored.
func ReadGroups(p string) ([][]string, error) {
	var groups [][]string
	var group []string

	err := ForEachLine(p, func(line string) error {
		if strings.TrimSpace(line) == "" {
			if len(group) > 0 {
				groups = append(groups, group)
				group = nil
			}
			return nil
		}

		group = append(group, line)
		return nil
	})
	if err != nil {
		return nil, err
	}

	if len(group) > 0 {
		groups = append(groups, group)
	}

	return groups, nil
}

// MustReadGroups reads blank-line-separated groups from the file at p and panics on error.
func MustReadGroups(p string) [][]string {
	groups, err := ReadGroups(p)
	if err != nil {
		panic(err)
	}

	return groups
}
