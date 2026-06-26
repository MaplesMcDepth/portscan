package main

import (
	"bytes"
	"encoding/json"
	"io"
	"net"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"
)

func captureStdout(t *testing.T, fn func()) string {
	t.Helper()

	original := os.Stdout
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatalf("create stdout pipe: %v", err)
	}
	os.Stdout = writer
	defer func() {
		os.Stdout = original
	}()

	fn()

	if err := writer.Close(); err != nil {
		t.Fatalf("close stdout writer: %v", err)
	}

	output, err := io.ReadAll(reader)
	if err != nil {
		t.Fatalf("read captured stdout: %v", err)
	}
	return string(output)
}

func TestParsePortsSupportsCommonRangeAndList(t *testing.T) {
	if got := parsePorts("common"); !reflect.DeepEqual(got, commonPorts) {
		t.Fatalf("parsePorts(common) = %v, want %v", got, commonPorts)
	}

	got := parsePorts("22, 80, 100-102, 65536, 0, nope")
	want := []int{22, 80, 100, 101, 102}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("parsePorts(custom) = %v, want %v", got, want)
	}
}

func TestGuessServiceIncludesKnownAndUnknownPorts(t *testing.T) {
	if got := guessService(443); got != "https" {
		t.Fatalf("guessService(443) = %q, want https", got)
	}
	if got := guessService(12345); got != "" {
		t.Fatalf("guessService(12345) = %q, want empty string", got)
	}
}

func TestScanMarksOpenAndClosedPorts(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	defer listener.Close()

	openPort := listener.Addr().(*net.TCPAddr).Port
	closedPort := openPort + 1

	results := scan("127.0.0.1", []int{closedPort, openPort}, 100*time.Millisecond, 2)
	if len(results) != 2 {
		t.Fatalf("scan() returned %d results, want 2", len(results))
	}

	if results[0].Port != openPort || !results[0].Open {
		t.Fatalf("first result = %+v, want open port %d", results[0], openPort)
	}
	if results[1].Port != closedPort || results[1].Open {
		t.Fatalf("second result = %+v, want closed port %d", results[1], closedPort)
	}
}

func TestPrintTableHonorsOnlyOpenFilter(t *testing.T) {
	output := captureStdout(t, func() {
		printTable([]Result{
			{Port: 22, Open: true, Service: "ssh"},
			{Port: 81, Open: false},
		}, true)
	})

	if !strings.Contains(output, "22") || !strings.Contains(output, "open") {
		t.Fatalf("expected open port in output:\n%s", output)
	}
	if strings.Contains(output, "81") || strings.Contains(output, "closed") {
		t.Fatalf("closed port should be filtered:\n%s", output)
	}
	if !strings.Contains(output, "1/2 ports open") {
		t.Fatalf("expected open count summary:\n%s", output)
	}
}

func TestPrintJSONEmitsStructuredOutput(t *testing.T) {
	output := captureStdout(t, func() {
		printJSON([]Result{{Port: 53, Open: true, Service: "dns"}})
	})

	var got []Result
	if err := json.NewDecoder(bytes.NewBufferString(output)).Decode(&got); err != nil {
		t.Fatalf("decode JSON output: %v\noutput:\n%s", err, output)
	}
	want := []Result{{Port: 53, Open: true, Service: "dns"}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("JSON output = %+v, want %+v", got, want)
	}
}
