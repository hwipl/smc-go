package socket

import (
	"log"
	"net"
	"testing"
)

// Specific port tests could fail because address/port is already in use.
// Run them in individual test functions and skip in case of listen error.

func TestListenSpecificIPv4(t *testing.T) {
	var want, got string
	var l net.Listener
	var err error

	// test specific ip, specific port, ipv4
	l, err = Listen("127.0.0.1:50001")
	if err != nil {
		t.Skip(err)
	}
	want = "127.0.0.1:50001"
	got = l.Addr().String()
	if got != want {
		t.Errorf("Addr() = %s; want %s", got, want)
	}
	if err := l.Close(); err != nil {
		log.Print(err)
	}
}

func TestListenSpecificAllIPv4(t *testing.T) {
	var want, got string
	var l net.Listener
	var err error

	// test all ips, specific port, ipv4
	l, err = Listen("0.0.0.0:50002")
	if err != nil {
		t.Skip(err)
	}
	want = "0.0.0.0:50002"
	got = l.Addr().String()
	if got != want {
		t.Errorf("Addr() = %s; want %s", got, want)
	}
	if err := l.Close(); err != nil {
		log.Print(err)
	}
}

func TestListenSpecificIPv6(t *testing.T) {
	var want, got string
	var l net.Listener
	var err error

	// test specific ip, specific port, ipv6
	l, err = Listen("[::1]:50003")
	if err != nil {
		t.Skip(err)
	}
	want = "[::1]:50003"
	got = l.Addr().String()
	if got != want {
		t.Errorf("Addr() = %s; want %s", got, want)
	}
	if err := l.Close(); err != nil {
		log.Print(err)
	}
}

func TestListenSpecificAllIPv6(t *testing.T) {
	var want, got string
	var l net.Listener
	var err error

	// test all ips, specific port, ipv6
	l, err = Listen("[::]:50004")
	if err != nil {
		t.Skip(err)
	}
	want = "[::]:50004"
	got = l.Addr().String()
	if got != want {
		t.Errorf("Addr() = %s; want %s", got, want)
	}
	if err := l.Close(); err != nil {
		log.Print(err)
	}
}

func TestListenHostname(t *testing.T) {
	var want4, want6, got string
	var l net.Listener
	var err error

	// test with hostname, specific port
	l, err = Listen("localhost:50005")
	if err != nil {
		t.Skip(err)
	}
	want4 = "127.0.0.1:50005"
	want6 = "[::1]:50005"
	got = l.Addr().String()
	if got != want4 && got != want6 {
		t.Errorf("Addr() = %s; want %s or %s", got, want4, want6)
	}
	if err := l.Close(); err != nil {
		log.Print(err)
	}
}

func TestListenIPv6Zone(t *testing.T) {
	var want, got string
	var l net.Listener
	var err error

	// test specific ip, specific port, ipv6 with zone
	l, err = Listen("[::1%lo]:50006")
	if err != nil {
		t.Skip(err)
	}
	want = "[::1]:50006"
	got = l.Addr().String()
	if got != want {
		t.Errorf("Addr() = %s; want %s", got, want)
	}
	if err := l.Close(); err != nil {
		log.Print(err)
	}
}

func TestListenNoHost(t *testing.T) {
	var want4, want6, got string
	var l net.Listener
	var err error

	// test without host, specific port
	l, err = Listen(":50007")
	if err != nil {
		t.Skip(err)
	}
	want4 = "0.0.0.0:50007"
	want6 = "[::]:50007"
	got = l.Addr().String()
	if got != want4 && got != want6 {
		t.Errorf("Addr() = %s; want %s or %s", got, want4, want6)
	}
	if err := l.Close(); err != nil {
		log.Print(err)
	}
}

func TestListenNoPort(t *testing.T) {
	var want, got string
	var l net.Listener
	var err error

	// test specific ip, no port, ipv4
	l, err = Listen("127.0.0.1:")
	if err != nil {
		log.Fatal(err)
	}
	want = "127.0.0.1:"
	got = l.Addr().String()[:10]
	if got != want {
		t.Errorf("Addr() = %s; want %s", got, want)
	}
	if err := l.Close(); err != nil {
		log.Print(err)
	}
}

func TestListenNoHostNoPort(t *testing.T) {
	var want, got string
	var l net.Listener
	var err error

	// test without host, no port
	l, err = Listen(":")
	if err != nil {
		log.Fatal(err)
	}
	want = "0.0.0.0:"
	got = l.Addr().String()[:8]
	if got != want {
		t.Errorf("Addr() = %s; want %s", got, want)
	}
	if err := l.Close(); err != nil {
		log.Print(err)
	}
}

func TestListenServiceNameIPv4(t *testing.T) {
	var want, got string
	var l net.Listener
	var err error

	// test specific ip, service name, ipv4
	l, err = Listen("127.0.0.1:inspider")
	if err != nil {
		t.Skip(err)
	}
	want = "127.0.0.1:49150"
	got = l.Addr().String()
	if got != want {
		t.Errorf("Addr() = %s; want %s", got, want)
	}
	if err := l.Close(); err != nil {
		log.Print(err)
	}
}

func TestListenServiceNameIPv6(t *testing.T) {
	var want, got string
	var l net.Listener
	var err error

	// test specific ip, service name, ipv6
	l, err = Listen("[::1]:inspider")
	if err != nil {
		t.Skip(err)
	}
	want = "[::1]:49150"
	got = l.Addr().String()
	if got != want {
		t.Errorf("Addr() = %s; want %s", got, want)
	}
	if err := l.Close(); err != nil {
		log.Print(err)
	}
}

func TestListen(t *testing.T) {
	var want, got string
	var l net.Listener
	var err error

	// test specific ip, random port, ipv4
	l, err = Listen("127.0.0.1:0")
	if err != nil {
		log.Fatal(err)
	}
	want = "127.0.0.1:"          // ignore port
	got = l.Addr().String()[:10] // ignore port
	if got != want {
		t.Errorf("Addr() = %s; want %s", got, want)
	}
	if err := l.Close(); err != nil {
		log.Print(err)
	}

	// test all ips, random port, ipv4
	l, err = Listen("0.0.0.0:0")
	if err != nil {
		log.Fatal(err)
	}
	want = "0.0.0.0:"           // ignore port
	got = l.Addr().String()[:8] // ignore port
	if got != want {
		t.Errorf("Addr() = %s; want %s", got, want)
	}
	if err := l.Close(); err != nil {
		log.Print(err)
	}

	// test specific ip, random port, ipv6
	l, err = Listen("[::1]:0")
	if err != nil {
		log.Fatal(err)
	}
	want = "[::1]:"             // ignore port
	got = l.Addr().String()[:6] // ignore port
	if got != want {
		t.Errorf("Addr() = %s; want %s", got, want)
	}
	if err := l.Close(); err != nil {
		log.Print(err)
	}

	// test all ips, random port, ipv6
	l, err = Listen("[::]:0")
	if err != nil {
		log.Fatal(err)
	}
	want = "[::]:"              // ignore port
	got = l.Addr().String()[:5] // ignore port
	if got != want {
		t.Errorf("Addr() = %s; want %s", got, want)
	}
	if err := l.Close(); err != nil {
		log.Print(err)
	}
}
