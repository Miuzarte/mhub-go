package mhub

import (
	"bufio"
	"net"
	"strconv"
	"strings"
	"testing"
	"time"
)

// newRemoteTestServer 创建隔离 runtime + 随机端口 RemoteServer
func newRemoteTestServer(t *testing.T, inj Injector) (*RemoteServer, *fakeInjector) {
	t.Helper()
	fi, ok := inj.(*fakeInjector)
	if !ok {
		fi = &fakeInjector{}
		inj = fi
	}
	r := newTestRuntime(t, Options{Injector: inj})
	s, err := NewRemoteServer(r, "127.0.0.1:0")
	if err != nil {
		t.Fatalf("NewRemoteServer: %v", err)
	}
	t.Cleanup(func() { _ = s.Close() })
	return s, fi
}

// dialRemote 连接远程 server, 返回连接与扫描器
func dialRemote(t *testing.T, s *RemoteServer) (net.Conn, *bufio.Scanner) {
	t.Helper()
	conn, err := net.DialTimeout("tcp", s.Addr().String(), 5*time.Second)
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	return conn, bufio.NewScanner(conn)
}

func sendRemote(t *testing.T, conn net.Conn, line string) {
	t.Helper()
	_ = conn.SetWriteDeadline(time.Now().Add(5 * time.Second))
	if _, err := conn.Write([]byte(line + "\n")); err != nil {
		t.Fatalf("write: %v", err)
	}
}

func TestRemoteMove(t *testing.T) {
	s, fi := newRemoteTestServer(t, nil)
	conn, _ := dialRemote(t, s)

	sendRemote(t, conn, `{"t":"move","dx":3,"dy":2}`)
	sendRemote(t, conn, `{"t":"move","dx":-1,"dy":4,"mark":true}`)

	waitFor(t, 2*time.Second, "move calls", func() bool {
		return len(fi.Calls()) == 2
	})
	calls := fi.Calls()
	if calls[0] != "moveRel 3 2" {
		t.Fatalf("unmarked move = %q", calls[0])
	}
	want := "moveRelExtra -1 4 extra=" + strconv.FormatUint(remoteExtraInfo, 16)
	if calls[1] != want {
		t.Fatalf("marked move = %q, want %q", calls[1], want)
	}
}

func TestRemoteBtnWheel(t *testing.T) {
	s, fi := newRemoteTestServer(t, nil)
	conn, _ := dialRemote(t, s)

	sendRemote(t, conn, `{"t":"btn","b":1,"down":true}`)
	sendRemote(t, conn, `{"t":"btn","b":2,"down":false}`)
	sendRemote(t, conn, `{"t":"wheel","clicks":3}`)

	waitFor(t, 2*time.Second, "btn/wheel calls", func() bool {
		return len(fi.Calls()) == 3
	})
	calls := fi.Calls()
	if calls[0] != "mouseBtn 1 down=true" {
		t.Fatalf("btn down = %q", calls[0])
	}
	if calls[1] != "mouseBtn 2 down=false" {
		t.Fatalf("btn up = %q", calls[1])
	}
	if calls[2] != "wheel 3" {
		t.Fatalf("wheel = %q", calls[2])
	}
}

func TestRemotePing(t *testing.T) {
	s, _ := newRemoteTestServer(t, nil)
	conn, sc := dialRemote(t, s)

	sendRemote(t, conn, `{"t":"ping"}`)
	_ = conn.SetReadDeadline(time.Now().Add(2 * time.Second))
	if !sc.Scan() {
		t.Fatalf("no pong: %v", sc.Err())
	}
	if got := strings.TrimSpace(sc.Text()); got != `{"t":"pong"}` {
		t.Fatalf("pong = %q", got)
	}
}

func TestRemoteBadMessageKeepsConn(t *testing.T) {
	s, fi := newRemoteTestServer(t, nil)
	conn, _ := dialRemote(t, s)

	// 坏 JSON 只记日志, 不中断连接
	sendRemote(t, conn, `not json`)
	sendRemote(t, conn, `{"t":"move","dx":7,"dy":8}`)

	waitFor(t, 2*time.Second, "move after bad json", func() bool {
		return len(fi.Calls()) == 1
	})
	if calls := fi.Calls(); calls[0] != "moveRel 7 8" {
		t.Fatalf("move = %q", calls[0])
	}
}

func TestRemoteUnknownCommandKeepsConn(t *testing.T) {
	s, fi := newRemoteTestServer(t, nil)
	conn, _ := dialRemote(t, s)

	sendRemote(t, conn, `{"t":"explode"}`)
	sendRemote(t, conn, `{"t":"wheel","clicks":1}`)

	waitFor(t, 2*time.Second, "wheel after unknown", func() bool {
		return len(fi.Calls()) == 1
	})
	if calls := fi.Calls(); calls[0] != "wheel 1" {
		t.Fatalf("wheel = %q", calls[0])
	}
}

func TestRemoteClose(t *testing.T) {
	s, _ := newRemoteTestServer(t, nil)
	conn, _ := dialRemote(t, s)
	if err := s.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	// 连接应被关闭
	_ = conn.SetReadDeadline(time.Now().Add(2 * time.Second))
	buf := make([]byte, 1)
	if _, err := conn.Read(buf); err == nil {
		t.Fatal("expected read error after Close")
	}
}
