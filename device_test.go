package mhub

import (
	"context"
	"encoding/json"
	"errors"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestRegisterExtensionErrors(t *testing.T) {
	if err := RegisterExtension("", func(json.RawMessage, func(string, ...any)) (DeviceExtension, error) {
		return nil, nil
	}); err == nil {
		t.Fatal("empty name should fail")
	}
	if err := RegisterExtension("dup", nil); err == nil {
		t.Fatal("nil factory should fail")
	}
	factory := func(json.RawMessage, func(string, ...any)) (DeviceExtension, error) {
		return newFakeDeviceExtension(), nil
	}
	registerFakeExtension(t, "dup", factory)
	if err := RegisterExtension("dup", factory); err == nil || !strings.Contains(err.Error(), "already registered") {
		t.Fatalf("duplicate register should fail, got %v", err)
	}
}

func TestRegisteredExtensionsSorted(t *testing.T) {
	registerFakeExtension(t, "zebra", func(json.RawMessage, func(string, ...any)) (DeviceExtension, error) {
		return newFakeDeviceExtension(), nil
	})
	registerFakeExtension(t, "alpha", func(json.RawMessage, func(string, ...any)) (DeviceExtension, error) {
		return newFakeDeviceExtension(), nil
	})
	got := RegisteredExtensions()
	want := []string{"alpha", "zebra"}
	if len(got) != len(want) || got[0] != want[0] || got[1] != want[1] {
		t.Fatalf("RegisteredExtensions = %v, want %v", got, want)
	}
}

func TestDeviceExtensionSideButtonEvents(t *testing.T) {
	dir := t.TempDir()
	logPath := filepath.Join(dir, "device.log")
	writeLoggingScript(t, dir, "demo", logPath)
	ext := newFakeDeviceExtension()
	registerFakeExtension(t, "fake", func(json.RawMessage, func(string, ...any)) (DeviceExtension, error) {
		return ext, nil
	})
	r := newTestRuntime(t, Options{
		RootDir:          dir,
		DeviceExtensions: []string{"fake"},
		DeviceExtensionSettings: map[string]json.RawMessage{
			"fake": json.RawMessage(`{"pid":1}`),
		},
	})

	waitFor(t, 3*time.Second, "activated", func() bool {
		return strings.Contains(readLog(t, logPath), "PROFILE_ACTIVATED")
	})

	ext.setDown(7, true)
	ext.send(7, true)
	waitFor(t, 3*time.Second, "logical button 7 press", func() bool {
		return strings.Contains(readLog(t, logPath), "MOUSE_BUTTON_PRESSED 7 mouse")
	})
	if !r.IsMouseButtonPressed(7) {
		t.Fatal("logical button 7 should be pressed")
	}

	ext.setDown(7, false)
	ext.send(7, false)
	waitFor(t, 3*time.Second, "logical button 7 release", func() bool {
		return strings.Contains(readLog(t, logPath), "MOUSE_BUTTON_RELEASED 7 mouse")
	})
	if r.IsMouseButtonPressed(7) {
		t.Fatal("logical button 7 should be released")
	}
	if r.IsMouseButtonPressed(99) {
		t.Fatal("unknown button should report false")
	}
}

func TestDeviceExtensionButtonDownAggregate(t *testing.T) {
	extA := newFakeDeviceExtension()
	extB := newFakeDeviceExtension()
	registerFakeExtension(t, "agg-a", func(json.RawMessage, func(string, ...any)) (DeviceExtension, error) {
		return extA, nil
	})
	registerFakeExtension(t, "agg-b", func(json.RawMessage, func(string, ...any)) (DeviceExtension, error) {
		return extB, nil
	})
	r := newTestRuntime(t, Options{DeviceExtensions: []string{"agg-a", "agg-b"}})

	extB.setDown(8, true)
	waitFor(t, 3*time.Second, "extB reports button 8", func() bool {
		return r.IsMouseButtonPressed(8)
	})
}

func TestDeviceExtensionSettingsPassed(t *testing.T) {
	var (
		mu  sync.Mutex
		got json.RawMessage
	)
	registerFakeExtension(t, "settings", func(settings json.RawMessage, _ func(string, ...any)) (DeviceExtension, error) {
		mu.Lock()
		defer mu.Unlock()
		got = append(json.RawMessage(nil), settings...)
		return newFakeDeviceExtension(), nil
	})
	newTestRuntime(t, Options{
		DeviceExtensions: []string{"settings"},
		DeviceExtensionSettings: map[string]json.RawMessage{
			"settings": json.RawMessage(`{"pid":50495}`),
		},
	})
	waitFor(t, 3*time.Second, "factory settings captured", func() bool {
		mu.Lock()
		defer mu.Unlock()
		return got != nil
	})
	mu.Lock()
	defer mu.Unlock()
	if string(got) != `{"pid":50495}` {
		t.Fatalf("settings = %s", got)
	}
}

func TestDeviceExtensionStartErrorCloses(t *testing.T) {
	ext := &startFailExtension{fakeDeviceExtension: newFakeDeviceExtension()}
	registerFakeExtension(t, "badext", func(json.RawMessage, func(string, ...any)) (DeviceExtension, error) {
		return ext, nil
	})
	_ = newTestRuntime(t, Options{DeviceExtensions: []string{"badext"}})
	// 扩展在 Start 返回错误后应立即被 Close
	waitFor(t, 3*time.Second, "extension closed after start error", func() bool {
		return ext.isClosed()
	})
}

func TestDeviceExtensionFactoryError(t *testing.T) {
	dir := t.TempDir()
	logPath := filepath.Join(dir, "device.log")
	writeLoggingScript(t, dir, "demo", logPath)
	registerFakeExtension(t, "badfactory", func(json.RawMessage, func(string, ...any)) (DeviceExtension, error) {
		return nil, errors.New("factory fail")
	})
	_ = newTestRuntime(t, Options{RootDir: dir, DeviceExtensions: []string{"badfactory"}})
	waitFor(t, 3*time.Second, "script still works after factory error", func() bool {
		return strings.Contains(readLog(t, logPath), "PROFILE_ACTIVATED")
	})
}

func TestDeviceExtensionClosedOnRuntimeClose(t *testing.T) {
	ext := newFakeDeviceExtension()
	registerFakeExtension(t, "closeme", func(json.RawMessage, func(string, ...any)) (DeviceExtension, error) {
		return ext, nil
	})
	r := newTestRuntime(t, Options{DeviceExtensions: []string{"closeme"}})
	waitFor(t, 3*time.Second, "extension started", func() bool {
		return ext.isStarted()
	})
	_ = r.Close()
	if !ext.isClosed() {
		t.Fatal("extension should be closed on runtime close")
	}
}

type startFailExtension struct {
	*fakeDeviceExtension
}

func (f *startFailExtension) Start(context.Context) error {
	return errors.New("start fail")
}
