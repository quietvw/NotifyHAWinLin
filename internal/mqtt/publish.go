package mqtt

import (
	"crypto/tls"
	"encoding/binary"
	"fmt"
	"io"
	"net"
	"strconv"
	"strings"
	"time"

	"github.com/quietvw/NotifyHAWinLin/internal/config"
)

const timeout = 10 * time.Second

func Publish(cfg config.Config, topic string, payload []byte) error {
	address := net.JoinHostPort(cfg.BrokerHost, strconv.Itoa(cfg.BrokerPort))
	dialer := net.Dialer{Timeout: timeout}
	var conn net.Conn
	var err error
	if cfg.TLS {
		conn, err = tls.DialWithDialer(&dialer, "tcp", address, &tls.Config{
			MinVersion: tls.VersionTLS12,
			ServerName: cfg.BrokerHost,
		})
	} else {
		conn, err = dialer.Dial("tcp", address)
	}
	if err != nil {
		return fmt.Errorf("connect to MQTT broker: %w", err)
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(timeout))

	connect, err := connectPacket(cfg)
	if err != nil {
		return err
	}
	if err := writeAll(conn, connect); err != nil {
		return fmt.Errorf("send MQTT CONNECT: %w", err)
	}
	if err := readConnack(conn); err != nil {
		return err
	}

	packet, err := publishPacket(topic, payload)
	if err != nil {
		return err
	}
	if err := writeAll(conn, packet); err != nil {
		return fmt.Errorf("send MQTT PUBLISH: %w", err)
	}
	if err := writeAll(conn, []byte{0xe0, 0x00}); err != nil {
		return fmt.Errorf("send MQTT DISCONNECT: %w", err)
	}
	return nil
}

func connectPacket(cfg config.Config) ([]byte, error) {
	flags := byte(0x02)
	if cfg.Username != "" {
		flags |= 0x80
		if cfg.Password != "" {
			flags |= 0x40
		}
	}
	body := []byte{0, 4, 'M', 'Q', 'T', 'T', 4, flags, 0, 30}
	body = appendString(body, cfg.ClientID)
	if cfg.Username != "" {
		body = appendString(body, cfg.Username)
	}
	if cfg.Username != "" && cfg.Password != "" {
		body = appendString(body, cfg.Password)
	}
	return packet(0x10, body)
}

func publishPacket(topic string, payload []byte) ([]byte, error) {
	if topic == "" {
		return nil, fmt.Errorf("MQTT topic cannot be empty")
	}
	if len(topic) > 65535 {
		return nil, fmt.Errorf("MQTT topic exceeds the maximum of 65535 bytes")
	}
	if strings.ContainsAny(topic, "#+\x00") {
		return nil, fmt.Errorf("MQTT publish topic cannot contain wildcards or null bytes")
	}
	body := appendString(nil, topic)
	body = append(body, payload...)
	return packet(0x31, body)
}

func readConnack(conn net.Conn) error {
	header := make([]byte, 2)
	if _, err := io.ReadFull(conn, header); err != nil {
		return fmt.Errorf("read MQTT CONNACK: %w", err)
	}
	if header[0] != 0x20 || header[1] != 2 {
		return fmt.Errorf("invalid MQTT CONNACK packet")
	}
	body := make([]byte, 2)
	if _, err := io.ReadFull(conn, body); err != nil {
		return fmt.Errorf("read MQTT CONNACK body: %w", err)
	}
	if body[1] != 0 {
		return fmt.Errorf("MQTT broker rejected connection (code %d)", body[1])
	}
	return nil
}

func packet(header byte, body []byte) ([]byte, error) {
	if len(body) > 268435455 {
		return nil, fmt.Errorf("MQTT packet is too large")
	}
	result := []byte{header}
	length := len(body)
	for {
		digit := byte(length % 128)
		length /= 128
		if length > 0 {
			digit |= 0x80
		}
		result = append(result, digit)
		if length == 0 {
			break
		}
	}
	return append(result, body...), nil
}

func appendString(dst []byte, value string) []byte {
	dst = binary.BigEndian.AppendUint16(dst, uint16(len(value)))
	return append(dst, value...)
}

func writeAll(writer io.Writer, data []byte) error {
	for len(data) > 0 {
		n, err := writer.Write(data)
		if err != nil {
			return err
		}
		if n == 0 {
			return io.ErrShortWrite
		}
		data = data[n:]
	}
	return nil
}
