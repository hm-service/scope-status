package app

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"github.com/hm-service/scope-status/core"
	"github.com/hm-service/scope-status/i18n"
)

func TestMain(m *testing.M) {
	slog.SetDefault(slog.New(slog.NewJSONHandler(io.Discard, nil)))
	os.Exit(m.Run())
}

func parseSource(t *testing.T, body string) *core.Source {
	t.Helper()
	source, err := core.ParseSource("test.yaml", []byte(body))
	if err != nil {
		t.Fatalf("配置解析失败：%v", err)
	}
	return source
}

func listenTCP(t *testing.T) string {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("起不了监听：%v", err)
	}
	t.Cleanup(func() { listener.Close() })
	return listener.Addr().String()
}

func closedAddress(t *testing.T) string {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("起不了监听：%v", err)
	}
	address := listener.Addr().String()
	listener.Close()
	return address
}

func tcpSource(t *testing.T, addresses ...string) *core.Source {
	t.Helper()
	body := "title: 测试\nprobe:\n  timeout: 0.5\nservices:\n"
	for index, address := range addresses {
		host, rawPort, err := net.SplitHostPort(address)
		if err != nil {
			t.Fatalf("地址 %q 没有端口：%v", address, err)
		}
		port, err := strconv.Atoi(rawPort)
		if err != nil {
			t.Fatalf("端口 %q 不是数字：%v", rawPort, err)
		}
		body += fmt.Sprintf("  - name: 机器%d\n    host: %s\n    port: %d\n    protocol: tcp\n", index, host, port)
	}
	return parseSource(t, body)
}

func viewStub(snapshot *core.Snapshot, lang i18n.Lang, reused bool) any {
	return map[string]any{"title": snapshot.TitleText(lang), "reused": reused}
}

func TestRefreshBuildsSnapshot(t *testing.T) {
	live := listenTCP(t)
	dead := closedAddress(t)
	monitor := NewMonitor(tcpSource(t, live, dead), "", 0)

	snapshot, err := monitor.Refresh()
	if err != nil {
		t.Fatalf("探测失败：%v", err)
	}
	if snapshot.ServicesSummary.Total != 2 || snapshot.ServicesSummary.Online != 1 || snapshot.ServicesSummary.Offline != 1 {
		t.Fatalf("概览不对：%+v", snapshot.ServicesSummary)
	}
	if len(snapshot.ServicesGroups) != 1 || snapshot.ServicesGroups[0].Category.ID != "service" || snapshot.ServicesGroups[0].Online != 1 {
		t.Fatalf("分组不对：%+v", snapshot.ServicesGroups)
	}
	if !snapshot.Services[0].Online || snapshot.Services[0].LatencyMs == nil {
		t.Fatalf("第一个服务应该通：%+v", snapshot.Services[0])
	}
	if snapshot.Services[1].Online || snapshot.Services[1].Status != core.StatusDown {
		t.Fatalf("第二个服务应该不通：%+v", snapshot.Services[1])
	}
	if snapshot.GeneratedAt.IsZero() {
		t.Fatalf("快照元信息不对：%+v", snapshot)
	}
}

// unresolvable 是一个「一定解析不了」的域名：超过 DNS 允许的总长（253），任何解析器都只会回
// DNSError。不能拿 nope.invalid 这类保留域名当样本——本地 DNS 劫持 / fake-ip 会把它解析成一个
// 真实地址，测试就变成看环境脸色（实测有机器把它解到 198.18.0.189）。
const unresolvable = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa.invalid"

func TestProbeFailureSurfaces(t *testing.T) {
	source := parseSource(t, fmt.Sprintf("probe:\n  timeout: 0.3\nservices:\n  - name: 小明\n    host: %s\n    port: 1234\n    protocol: tcp\n", unresolvable))
	monitor := NewMonitor(source, "", 0)
	_, err := monitor.Refresh()
	if err == nil {
		t.Fatal("解析不了的地址应该报错，不能编一个状态")
	}
	var business *core.Error
	if !errors.As(err, &business) || business.Key != i18n.KeyProbeDNS {
		t.Fatalf("错误不对：%v", err)
	}
}

func TestSnapshotReuseDependsOnStreamLoop(t *testing.T) {
	live := listenTCP(t)
	source := tcpSource(t, live)

	looping := NewMonitor(source, "", time.Minute)
	if snapshot, reused, err := looping.Snapshot(false); snapshot != nil || reused || err != nil {
		t.Fatalf("还没有第一帧时应该回 204 语义：%+v reused=%v err=%v", snapshot, reused, err)
	}
	if _, err := looping.Refresh(); err != nil {
		t.Fatalf("探测失败：%v", err)
	}
	if _, reused, err := looping.Snapshot(false); err != nil || !reused {
		t.Fatalf("有循环时应该复用快照：reused=%v err=%v", reused, err)
	}
	if _, reused, err := looping.Snapshot(true); err != nil || reused {
		t.Fatalf("强制探测不该算复用：reused=%v err=%v", reused, err)
	}

	onDemand := NewMonitor(source, "", 0)
	if _, _, err := onDemand.Snapshot(false); err != nil {
		t.Fatalf("没有循环时按需探测：%v", err)
	}
	if _, reused, err := onDemand.Snapshot(false); err != nil || reused {
		t.Fatalf("没有循环时每次都要真探：reused=%v err=%v", reused, err)
	}
}

func TestBroadcastToSubscribers(t *testing.T) {
	monitor := NewMonitor(tcpSource(t, listenTCP(t)), "", 0)
	monitor.SetSnapshotView(viewStub)
	sub := monitor.Subscribe(i18n.Zh)
	defer monitor.Unsubscribe(sub)

	if _, err := monitor.Refresh(); err != nil {
		t.Fatalf("探测失败：%v", err)
	}
	events := sub.Drain()
	if len(events) != 1 || events[0].Name != "snapshot" {
		t.Fatalf("订阅者应该收到一帧快照：%+v", events)
	}
	rendered, ok := events[0].Payload.Render(i18n.En).(map[string]any)
	if !ok || rendered["reused"] != false {
		t.Fatalf("负载没按语言渲染：%+v", rendered)
	}
	if monitor.Subscribers() != 1 {
		t.Fatalf("订阅者数 = %d", monitor.Subscribers())
	}
	monitor.Unsubscribe(sub)
	if monitor.Subscribers() != 0 {
		t.Fatalf("退订后订阅者数 = %d", monitor.Subscribers())
	}
}

// 队列满了丢最旧的：订阅者掉队不该拖住服务端。
func TestSubscriberQueueDropsOldest(t *testing.T) {
	monitor := NewMonitor(tcpSource(t), "", 0)
	sub := monitor.Subscribe(i18n.Zh)
	defer monitor.Unsubscribe(sub)
	for index := 0; index < subscriberQueue+3; index++ {
		monitor.Broadcast("messages", RawPayload{Value: index})
	}
	events := sub.Drain()
	if len(events) != subscriberQueue {
		t.Fatalf("队列长度 = %d，想要 %d", len(events), subscriberQueue)
	}
	if events[0].Payload.Render(i18n.Zh) != 3 {
		t.Fatalf("最旧的帧没被丢掉：%+v", events[0].Payload.Render(i18n.Zh))
	}
}

// 一轮探测整体失败（配置里有个域名解析不了）不该让循环退出：退出了就再也不会推快照，
// 前端只能看到一份冻住的旧快照。失败只记日志，下一轮继续；配置改对了要能自己恢复。
func TestStreamLoopKeepsGoingAfterProbeFailure(t *testing.T) {
	dir := t.TempDir()
	sourceFile := filepath.Join(dir, "source.yaml")
	write := func(body string) {
		t.Helper()
		if err := os.WriteFile(sourceFile, []byte(body), 0o600); err != nil {
			t.Fatalf("写配置失败：%v", err)
		}
	}
	bad := fmt.Sprintf("probe:\n  timeout: 0.2\nservices:\n  - name: 小明\n    host: %s\n    port: 1\n    protocol: tcp\n", unresolvable)
	good := "services:\n  - name: 小明\n    host: 127.0.0.1\n    port: 1\n    protocol: tcp\n"
	write(bad)
	monitor := NewMonitor(parseSource(t, bad), sourceFile, 10*time.Millisecond)
	monitor.SetSnapshotView(viewStub)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan struct{})
	go func() {
		monitor.Stream(ctx)
		close(done)
	}()
	time.Sleep(150 * time.Millisecond)
	select {
	case <-done:
		t.Fatal("探测失败不该让循环退出")
	default:
	}
	if monitor.Current() != nil {
		t.Fatal("失败的那轮不该留下快照")
	}

	// 把配置修好再重载：还活着的循环应该自己接着探出快照
	write(good)
	if _, _, err := monitor.Reload(); err != nil {
		t.Fatalf("重载失败：%v", err)
	}
	deadline := time.Now().Add(3 * time.Second)
	for monitor.Current() == nil && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if monitor.Current() == nil {
		t.Fatal("配置修好之后循环应该继续探出新快照")
	}
	cancel()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("取消后循环应该退出")
	}
}

func TestStreamLoopStopsOnCancel(t *testing.T) {
	monitor := NewMonitor(tcpSource(t, listenTCP(t)), "", 10*time.Millisecond)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		monitor.Stream(ctx)
		close(done)
	}()
	deadline := time.Now().Add(2 * time.Second)
	for monitor.Current() == nil && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	if monitor.Current() == nil {
		t.Fatal("循环应该探出第一帧")
	}
	cancel()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("取消后循环应该退出")
	}
}

func TestReload(t *testing.T) {
	dir := t.TempDir()
	sourceFile := filepath.Join(dir, "source.yaml")
	write := func(body string) {
		t.Helper()
		if err := os.WriteFile(sourceFile, []byte(body), 0o600); err != nil {
			t.Fatalf("写配置失败：%v", err)
		}
	}
	write("services:\n  - name: 小明\n    host: 127.0.0.1\n    port: 1\n    protocol: tcp\n")
	source, err := core.ParseSource(sourceFile, []byte("services:\n  - name: 小明\n    host: 127.0.0.1\n    port: 1\n    protocol: tcp\n"))
	if err != nil {
		t.Fatalf("解析失败：%v", err)
	}
	monitor := NewMonitor(source, sourceFile, 0)
	monitor.SetSnapshotView(viewStub)
	if _, err := monitor.Refresh(); err != nil {
		t.Fatalf("探测失败：%v", err)
	}

	write("services:\n  - name: 小明\n    host: 127.0.0.1\n    port: 1\n    protocol: tcp\n  - name: 小红\n    host: 127.0.0.1\n    port: 2\n    protocol: tcp\n")
	reloaded, snapshot, err := monitor.Reload()
	if err != nil {
		t.Fatalf("重载失败：%v", err)
	}
	if len(reloaded.Services) != 2 || monitor.ReloadCount() != 1 {
		t.Fatalf("重载结果不对：%d / %d", len(reloaded.Services), monitor.ReloadCount())
	}
	if snapshot == nil || len(snapshot.Services) != 2 {
		t.Fatalf("重载成功就该拿到新配置探出来的快照，现在 %+v", snapshot)
	}

	write("services: 1\n")
	if _, _, err := monitor.Reload(); err == nil {
		t.Fatal("配置写坏了应该报错")
	}
	if got := len(monitor.Source().Services); got != 2 {
		t.Fatalf("写坏了要保留旧配置，现在有 %d 个服务", got)
	}
}

// 回归：新配置能解析、但探测失败时，必须保持旧配置与旧快照继续生效。
// 之前是「先换配置、清快照，再探」，于是回 500 的同时新配置已经生效、看板还空掉了。
func TestReloadKeepsOldStateWhenProbeFails(t *testing.T) {
	dir := t.TempDir()
	sourceFile := filepath.Join(dir, "source.yaml")
	write := func(body string) {
		t.Helper()
		if err := os.WriteFile(sourceFile, []byte(body), 0o600); err != nil {
			t.Fatalf("写配置失败：%v", err)
		}
	}
	live := listenTCP(t)
	host, rawPort, err := net.SplitHostPort(live)
	if err != nil {
		t.Fatalf("监听地址没有端口：%v", err)
	}
	port, err := strconv.Atoi(rawPort)
	if err != nil {
		t.Fatalf("端口不是数字：%v", err)
	}
	good := fmt.Sprintf("probe:\n  timeout: 0.3\nservices:\n  - name: 小明\n    host: %s\n    port: %d\n    protocol: tcp\n", host, port)
	write(good)
	monitor := NewMonitor(parseSource(t, good), sourceFile, 0)
	monitor.SetSnapshotView(viewStub)
	before, err := monitor.Refresh()
	if err != nil {
		t.Fatalf("首轮探测失败：%v", err)
	}

	// 能解析，但域名解析不了：一轮探测整体失败
	write(fmt.Sprintf("probe:\n  timeout: 0.3\nservices:\n  - name: 小红\n    host: %s\n    port: 1\n    protocol: tcp\n  - name: 小刚\n    host: %s\n    port: %d\n    protocol: tcp\n", unresolvable, host, port))
	if _, _, err := monitor.Reload(); err == nil {
		t.Fatal("探测失败的重载应该回错误")
	}
	if got := len(monitor.Source().Services); got != 1 || monitor.Source().Services[0].Name != "小明" {
		t.Fatalf("重载失败后旧配置应该继续生效，现在有 %d 个服务", got)
	}
	current := monitor.Current()
	if current == nil || current.GeneratedAt != before.GeneratedAt {
		t.Fatalf("重载失败后旧快照应该继续生效：%+v", current)
	}
	if monitor.ReloadCount() != 0 {
		t.Fatalf("没成功的重载不该计数：%d", monitor.ReloadCount())
	}
}

func TestMonitorIgnoresNegativeStreamInterval(t *testing.T) {
	monitor := NewMonitor(tcpSource(t), "", -5*time.Second)
	if monitor.StreamInterval() != 0 {
		t.Fatalf("间隔 = %v", monitor.StreamInterval())
	}
}

// 回归：空闲时循环会睡一分钟，订阅者连上必须立刻把它叫醒——
// 否则首帧探得快的时候（比如图标改成异步之后），新打开的页面要僵一分钟。
func TestStreamWakesUpForNewSubscriber(t *testing.T) {
	monitor := NewMonitor(tcpSource(t, listenTCP(t)), "", 50*time.Millisecond)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan struct{})
	go func() {
		monitor.Stream(ctx)
		close(done)
	}()
	deadline := time.Now().Add(3 * time.Second)
	for monitor.Current() == nil && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	first := monitor.Current()
	if first == nil {
		t.Fatal("第一帧没出来")
	}
	// 没有订阅者：循环进入每分钟一次的空闲节奏
	time.Sleep(300 * time.Millisecond)
	if monitor.Current() != first {
		t.Fatal("空闲时不该再探")
	}
	sub := monitor.Subscribe(i18n.Zh)
	defer monitor.Unsubscribe(sub)
	if !waitForSnapshot(t, monitor, first, 2*time.Second) {
		t.Fatal("订阅者连上后没有被叫醒，快照还是旧的")
	}
	cancel()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("取消后循环没退出")
	}
}

func waitForSnapshot(t *testing.T, monitor *Monitor, previous *core.Snapshot, timeout time.Duration) bool {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if current := monitor.Current(); current != nil && current != previous {
			return true
		}
		time.Sleep(5 * time.Millisecond)
	}
	return false
}
