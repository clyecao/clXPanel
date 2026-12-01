package ldaputil

import (
	"net"
	"net/http/httptest"
	"strconv"
	"testing"

	ber "github.com/go-asn1-ber/asn1-ber"
	"github.com/go-ldap/ldap/v3"
)

func TestStartTLSPrecedesDirectoryBind(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	first := make(chan *ber.Packet, 1)
	go func() {
		conn, err := listener.Accept()
		if err != nil {
			first <- nil
			return
		}
		defer conn.Close()
		packet, _ := ber.ReadPacket(conn)
		first <- packet
	}()
	cfg := Config{Host: "127.0.0.1", Port: listener.Addr().(*net.TCPAddr).Port, BindDN: "directory-reader", Password: "test"}
	if _, err := FetchVlessFlags(cfg); err == nil {
		t.Fatal("directory did not negotiate TLS")
	}
	packet := <-first
	if packet == nil || len(packet.Children) != 2 {
		t.Fatal("missing LDAP request")
	}
	op := packet.Children[1]
	if op.Tag != ldap.ApplicationExtendedRequest || len(op.Children) != 1 || op.Children[0].Data.String() != "1.3.6.1.4.1.1466.20037" {
		t.Fatal("first operation must be StartTLS")
	}
}

func TestLDAPSRequiresTrustedCertificate(t *testing.T) {
	server := httptest.NewTLSServer(nil)
	defer server.Close()
	host, port, _ := net.SplitHostPort(server.Listener.Addr().String())
	portNum, _ := strconv.Atoi(port)
	conn, err := dial(Config{Host: host, Port: portNum, UseTLS: true})
	if err == nil {
		conn.Close()
		t.Fatal("untrusted directory certificate accepted")
	}
}
