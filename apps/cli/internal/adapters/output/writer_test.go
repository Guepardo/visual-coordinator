package output

import (
	"bytes"
	"testing"
)

func TestWriterJSONPassthrough(t *testing.T) {
	var out bytes.Buffer
	w := New("json", &out)
	if err := w.Print([]byte(`{"a":1}`)); err != nil {
		t.Fatalf("err: %v", err)
	}
	if out.String() != "{\"a\":1}\n" {
		t.Fatalf("out=%q", out.String())
	}
}

func TestWriterHumanPretty(t *testing.T) {
	var out bytes.Buffer
	w := New("human", &out)
	if err := w.Print([]byte(`{"a":1}`)); err != nil {
		t.Fatalf("err: %v", err)
	}
	want := "{\n  \"a\": 1\n}\n"
	if out.String() != want {
		t.Fatalf("out=%q want=%q", out.String(), want)
	}
}

func TestWriterHumanFallbackNonJSON(t *testing.T) {
	var out bytes.Buffer
	w := New("human", &out)
	if err := w.Print([]byte("ok")); err != nil {
		t.Fatalf("err: %v", err)
	}
	if out.String() != "ok\n" {
		t.Fatalf("out=%q", out.String())
	}
}

func TestWriterEmpty(t *testing.T) {
	var out bytes.Buffer
	w := New("human", &out)
	if err := w.Print(nil); err != nil {
		t.Fatalf("err: %v", err)
	}
	if out.String() != "" {
		t.Fatalf("out=%q", out.String())
	}
}
