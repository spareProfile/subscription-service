package handler

import (
	"bytes"
	"encoding/json"
	"io"
	"testing"
)

type testStruct struct {
	Field1 string `json:"field1"`
	Field2 int    `json:"field2"`
}

type testStruct2 struct {
	Field1 string `json:"field1"`
	Field3 bool   `json:"field3"`
}

func TestDecodeJson(t *testing.T) {
	inputStruct := testStruct{Field1: "test", Field2: 42}
	outputStruct := testStruct{}

	data, _ := json.Marshal(inputStruct)
	if err := decodeJSON(io.NopCloser(bytes.NewReader(data)), &outputStruct); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if outputStruct.Field1 != inputStruct.Field1 || outputStruct.Field2 != inputStruct.Field2 {
		t.Errorf("expected %v, got %v", inputStruct, outputStruct)
	}

	outputStruct2 := testStruct2{}
	if err := decodeJSON(io.NopCloser(bytes.NewReader(data)), &outputStruct2); err == nil {
		t.Fatal("expected error due to unknown field, but got none")
	}
}
