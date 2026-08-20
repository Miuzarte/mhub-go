package mhub

import (
	"bufio"
	"encoding/json"
	jsonv2 "encoding/json/v2"
	"fmt"
	"net"
	"sync"
	"time"
)

// remoteExtraInfo 是远程注入移动时携带的 dwExtraInfo 标记,
// 与识别方 (GoCVStreamer mouse 包 OurMouseExtraInfo) 约定一致,
// 识别方的 rawinput 依赖该标记区分 "自己注入的移动" 与 "用户真实移动"
const remoteExtraInfo = 0x474F4356

// remoteMsg 是远程控制指令, 换行分隔 JSON, 字段按指令类型复用
type remoteMsg struct {
	T      string          `json:"t"`
	Dx     int32           `json:"dx,omitzero"`
	Dy     int32           `json:"dy,omitzero"`
	Mark   bool            `json:"mark,omitzero"`
	B      int             `json:"b,omitzero"`
	Down   bool            `json:"down,omitzero"`
	Clicks int32           `json:"clicks,omitzero"`
	Key    string          `json:"key,omitzero"`
	Value  json.RawMessage `json:"value,omitzero"`
	Expr   string          `json:"expr,omitzero"`
}

// RemoteServer 接收外部程序 (如 GoCVStreamer) 的鼠标注入指令:
// streamer 算好 dx/dy 后通过 TCP 发送, 这里直接调用 Runtime 的注入器执行,
// 不经过脚本解释器, 保证低延迟
type RemoteServer struct {
	r *Runtime

	ln   net.Listener
	done chan struct{}

	connMu sync.Mutex
	conns  map[net.Conn]struct{}

	closeOnce sync.Once
}

// NewRemoteServer 在 addr 上启动 TCP 监听并开始接受连接
func NewRemoteServer(r *Runtime, addr string) (*RemoteServer, error) {
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return nil, fmt.Errorf("mhub: remote listen %s: %w", addr, err)
	}
	s := &RemoteServer{
		r:     r,
		ln:    ln,
		done:  make(chan struct{}),
		conns: make(map[net.Conn]struct{}),
	}
	go s.acceptLoop()
	return s, nil
}

// Addr 返回实际监听地址 (addr 为 :0 时用于测试)
func (s *RemoteServer) Addr() net.Addr {
	return s.ln.Addr()
}

// Close 停止监听并断开所有连接
func (s *RemoteServer) Close() error {
	s.closeOnce.Do(func() {
		close(s.done)
		_ = s.ln.Close()
		s.connMu.Lock()
		for c := range s.conns {
			_ = c.Close()
		}
		s.connMu.Unlock()
	})
	return nil
}

func (s *RemoteServer) acceptLoop() {
	for {
		conn, err := s.ln.Accept()
		if err != nil {
			select {
			case <-s.done:
				return
			default:
			}
			s.r.log.Warn().Err(err).Msg("remote: accept failed")
			return
		}
		s.connMu.Lock()
		s.conns[conn] = struct{}{}
		s.connMu.Unlock()
		go s.handleConn(conn)
	}
}

func (s *RemoteServer) handleConn(conn net.Conn) {
	defer func() {
		s.connMu.Lock()
		delete(s.conns, conn)
		s.connMu.Unlock()
		_ = conn.Close()
	}()

	remote := conn.RemoteAddr().String()
	s.r.log.Info().Str("remote", remote).Msg("remote client connected")
	defer s.r.log.Info().Str("remote", remote).Msg("remote client disconnected")

	scanner := bufio.NewScanner(conn)
	scanner.Buffer(make([]byte, 0, 4096), 1<<20)
	for scanner.Scan() {
		line := scanner.Bytes()
		if len(line) == 0 {
			continue
		}
		var msg remoteMsg
		if err := jsonv2.Unmarshal(line, &msg); err != nil {
			s.r.log.Debug().Str("remote", remote).Err(err).Msg("remote: bad message")
			continue
		}
		if err := s.dispatch(conn, msg); err != nil {
			s.r.log.Warn().Str("remote", remote).Err(err).Msg("remote: dispatch failed")
		}
	}
	if err := scanner.Err(); err != nil {
		select {
		case <-s.done:
		default:
			s.r.log.Debug().Str("remote", remote).Err(err).Msg("remote: read failed")
		}
	}
}

// dispatch 执行一条远程指令
func (s *RemoteServer) dispatch(conn net.Conn, msg remoteMsg) error {
	switch msg.T {
	case "move":
		if msg.Mark {
			return s.r.injector.MoveRelativeExtra(msg.Dx, msg.Dy, remoteExtraInfo)
		}
		return s.r.injector.MoveRelative(msg.Dx, msg.Dy)
	case "btn":
		return s.r.injector.MouseButton(msg.B, msg.Down)
	case "wheel":
		return s.r.injector.WheelClicks(msg.Clicks)
	case "ping":
		return s.write(conn, remoteMsg{T: "pong"})
	case "state":
		if msg.Key == "" {
			return fmt.Errorf("remote: state missing key")
		}
		var v any
		if err := jsonv2.Unmarshal(msg.Value, &v); err != nil {
			return fmt.Errorf("remote: state value: %w", err)
		}
		return s.r.InjectState(msg.Key, v)
	case "eval":
		if msg.Expr == "" {
			return fmt.Errorf("remote: eval missing expr")
		}
		return s.r.InjectExpr(msg.Expr)
	default:
		return fmt.Errorf("remote: unknown command %q", msg.T)
	}
}

func (s *RemoteServer) write(conn net.Conn, msg remoteMsg) error {
	data, err := jsonv2.Marshal(msg)
	if err != nil {
		return err
	}
	data = append(data, '\n')
	_ = conn.SetWriteDeadline(time.Now().Add(5 * time.Second))
	_, err = conn.Write(data)
	return err
}
