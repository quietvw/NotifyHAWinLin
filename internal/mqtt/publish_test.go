package mqtt

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
	"net"
	"strconv"
	"testing"
	"time"

	"github.com/quietvw/NotifyHAWinLin/internal/config"
)

func TestPublishPacketRetainsState(t *testing.T) {
	got, err := publishPacket("notifyhawinlin/pc/state", []byte("online"))
	if err != nil {
		t.Fatal(err)
	}
	want := []byte{0x31, 0x1f, 0, 23}
	want = append(want, []byte("notifyhawinlin/pc/stateonline")...)
	if !bytes.Equal(got, want) {
		t.Fatalf("publishPacket() = %v, want %v", got, want)
	}
}

func TestPacketEncodesRemainingLength(t *testing.T) {
	body := bytes.Repeat([]byte{1}, 130)
	got, err := packet(0x10, body)
	if err != nil {
		t.Fatal(err)
	}
	if got[1] != 0x82 || got[2] != 0x01 {
		t.Fatalf("remaining-length bytes = %v, want [130, 1]", got[1:3])
	}
}

func TestPublishExchangesMQTTPackets(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()

	serverErr := make(chan error, 1)
	go func() {
		conn, err := listener.Accept()
		if err != nil {
			serverErr <- err
			return
		}
		defer conn.Close()
		_ = conn.SetDeadline(time.Now().Add(2 * time.Second))
		connect, err := readPacket(conn)
		if err != nil {
			serverErr <- err
			return
		}
		if connect[0] != 0x10 {
			serverErr <- fmt.Errorf("first packet type = %x, want CONNECT", connect[0])
			return
		}
		if _, err := conn.Write([]byte{0x20, 0x02, 0x00, 0x00}); err != nil {
			serverErr <- err
			return
		}
		published, err := readPacket(conn)
		if err != nil {
			serverErr <- err
			return
		}
		want, _ := publishPacket("test/state", []byte("online"))
		if !bytes.Equal(published, want) {
			serverErr <- fmt.Errorf("published packet = %v, want %v", published, want)
			return
		}
		disconnected, err := readPacket(conn)
		if err != nil {
			serverErr <- err
			return
		}
		if !bytes.Equal(disconnected, []byte{0xe0, 0x00}) {
			serverErr <- fmt.Errorf("disconnect packet = %v", disconnected)
			return
		}
		serverErr <- nil
	}()

	_, portText, err := net.SplitHostPort(listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	port, err := strconv.Atoi(portText)
	if err != nil {
		t.Fatal(err)
	}
	if err := Publish(config.Config{
		BrokerHost: "127.0.0.1",
		BrokerPort: port,
		ClientID:   "test-client",
	}, "test/state", []byte("online")); err != nil {
		t.Fatal(err)
	}
	if err := <-serverErr; err != nil {
		t.Fatal(err)
	}
}

func TestAppendStringUsesBigEndianLength(t *testing.T) {
	got := appendString(nil, "mqtt")
	if binary.BigEndian.Uint16(got[:2]) != 4 {
		t.Fatalf("encoded string length = %d, want 4", binary.BigEndian.Uint16(got[:2]))
	}
}

func readPacket(reader io.Reader) ([]byte, error) {
	var header [1]byte
	if _, err := io.ReadFull(reader, header[:]); err != nil {
		return nil, err
	}
	packet := []byte{header[0]}
	remainingLength := 0
	multiplier := 1
	for {
		var encoded [1]byte
		if _, err := io.ReadFull(reader, encoded[:]); err != nil {
			return nil, err
		}
		packet = append(packet, encoded[0])
		remainingLength += int(encoded[0]&127) * multiplier
		if encoded[0]&128 == 0 {
			break
		}
		multiplier *= 128
	}
	body := make([]byte, remainingLength)
	if _, err := io.ReadFull(reader, body); err != nil {
		return nil, err
	}
	packet = append(packet, body...)
	return packet, nil
}
