package filehandler

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func writeTempFile(t *testing.T, content string) string {
	t.Helper()

	p := filepath.Join(t.TempDir(), "input.txt")
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatalf("write temp file: %v", err)
	}

	return p
}

func TestReadFileAndClose(t *testing.T) {
	p := writeTempFile(t, "a\nb")

	f := ReadFile(p)
	defer f.Close()

	line, err := f.ReadString('\n')
	if err != nil {
		t.Fatalf("ReadString: %v", err)
	}
	if line != "a\n" {
		t.Fatalf("ReadString = %q, want %q", line, "a\n")
	}
}

func TestReadLines(t *testing.T) {
	tests := []struct {
		name    string
		content string
		want    []string
	}{
		{name: "trailing newline", content: "a\nb\n", want: []string{"a", "b"}},
		{name: "no trailing newline", content: "a\nb", want: []string{"a", "b"}},
		{name: "crlf", content: "a\r\nb\r\n", want: []string{"a", "b"}},
		{name: "empty file", content: "", want: nil},
		{name: "blank lines", content: "a\n\nb\n", want: []string{"a", "", "b"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := writeTempFile(t, tt.content)

			got, err := ReadLines(p)
			if err != nil {
				t.Fatalf("ReadLines: %v", err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("ReadLines = %#v, want %#v", got, tt.want)
			}
		})
	}
}

func TestForEachLine(t *testing.T) {
	p := writeTempFile(t, "one\n\ntwo")

	var got []string
	err := ForEachLine(p, func(line string) error {
		got = append(got, line)
		return nil
	})
	if err != nil {
		t.Fatalf("ForEachLine: %v", err)
	}

	want := []string{"one", "", "two"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("lines = %#v, want %#v", got, want)
	}
}

func TestReadInts(t *testing.T) {
	p := writeTempFile(t, "57\n\n 42 \r\n-3")

	got, err := ReadInts(p)
	if err != nil {
		t.Fatalf("ReadInts: %v", err)
	}

	want := []int{57, 42, -3}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ReadInts = %#v, want %#v", got, want)
	}
}

func TestReadIntsInvalidValue(t *testing.T) {
	p := writeTempFile(t, "1\nnope\n")

	_, err := ReadInts(p)
	if err == nil {
		t.Fatal("ReadInts: expected an error")
	}

	if want := p + ":2"; !strings.Contains(err.Error(), want) {
		t.Fatalf("error = %q, want it to contain %q", err, want)
	}
}

func TestReadGroups(t *testing.T) {
	p := writeTempFile(t, "\na\nb\n\n\nc\nd\n")

	got, err := ReadGroups(p)
	if err != nil {
		t.Fatalf("ReadGroups: %v", err)
	}

	want := [][]string{{"a", "b"}, {"c", "d"}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ReadGroups = %#v, want %#v", got, want)
	}
}

func TestReadLinesMissingFile(t *testing.T) {
	p := filepath.Join(t.TempDir(), "missing.txt")

	if _, err := ReadLines(p); err == nil {
		t.Fatal("ReadLines: expected an error")
	}
}

func TestMustReadIntsMissingFilePanics(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("MustReadInts: expected a panic")
		}
	}()

	MustReadInts(filepath.Join(t.TempDir(), "missing.txt"))
}
