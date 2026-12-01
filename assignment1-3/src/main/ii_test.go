package main

import (
	"reflect"
	"testing"

	"src/mapreduce"
)

func TestMapF(t *testing.T) {
	got := mapF("test.txt", "Go, go! café 123 Go.")

	want := []mapreduce.KeyValue{
		{Key: "Go", Value: "test.txt"},
		{Key: "go", Value: "test.txt"},
		{Key: "café", Value: "test.txt"},
	}

	if !reflect.DeepEqual(got, want) {
		t.Errorf("mapF() = %v, want %v", got, want)
	}
}
func TestReduceF(t *testing.T) {
	got := reduceF("Go", []string{
		"file3.txt",
		"file1.txt",
		"file2.txt",
		"file1.txt",
	})

	want := "3 file1.txt,file2.txt,file3.txt"

	if got != want {
		t.Errorf("reduceF() = %q, want %q", got, want)
	}
}

func TestReduceFEmpty(t *testing.T) {
	got := reduceF("Go", []string{})
	want := "0 "

	if got != want {
		t.Errorf("reduceF() = %q, want %q", got, want)
	}
}
