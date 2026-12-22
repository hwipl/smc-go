package http

import (
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"testing"
)

func getHTTPBody(url string) string {
	resp, err := http.Get(url)
	if err != nil {
		log.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Fatal(err)
	}
	return fmt.Sprintf("%s", body)
}

func TestPrintHTTP(t *testing.T) {
	var want, got, url string

	// create custom listener with random port
	h := StartServer(":0")
	if h != &server {
		t.Errorf("got unequal; want equal")
	}
	port := h.Listener.Addr().(*net.TCPAddr).Port

	// get url with empty http buffer
	url = fmt.Sprintf("http://localhost:%d/", port)
	want = ""
	got = getHTTPBody(url)
	if got != want {
		t.Errorf("got = %s; want %s", got, want)
	}

	// get url with filled http buffer
	url = fmt.Sprintf("http://localhost:%d/", port)
	want = "hello world"
	n, err := fmt.Fprint(&h.Buffer, want)
	if err != nil {
		t.Fatal(err)
	}
	if n != len(want) {
		t.Fatalf("n = %d, want %d", n, len(want))
	}
	got = getHTTPBody(url)
	if got != want {
		t.Errorf("got = %s; want %s", got, want)
	}

	// get url (two times) with wrong flush, should not change reply
	url = fmt.Sprintf("http://localhost:%d/?flush=wrong", port)
	want = "hello world"
	got = getHTTPBody(url)
	got = getHTTPBody(url)
	if got != want {
		t.Errorf("got = %s; want %s", got, want)
	}

	// get url with flush
	url = fmt.Sprintf("http://localhost:%d/?flush=true", port)
	want = "hello world"
	got = getHTTPBody(url)
	if got != want {
		t.Errorf("got = %s; want %s", got, want)
	}

	// get url again after flush, should return nothing
	url = fmt.Sprintf("http://localhost:%d/", port)
	want = ""
	got = getHTTPBody(url)
	if got != want {
		t.Errorf("got = %s; want %s", got, want)
	}
}
