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
