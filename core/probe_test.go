package core

import (
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/hm-service/scope-status/i18n"
)

func TestProbeLink(t *testing.T) {
	cases := []struct {
		name         string
		status       int
		expectStatus int
		online       bool
		key          i18n.Key
	}{
		{"期望 200 拿到 200", 200, 200, true, i18n.KeyDetailLinkStatus},
		{"期望 204 拿到 200", 200, 204, false, i18n.KeyDetailLinkMismatch},
		{"期望 200 拿到 500", 500, 200, false, i18n.KeyDetailLinkStatus},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(testCase.status)
			}))
			defer server.Close()
			link := Link{Name: "站点", URL: server.URL, ExpectStatus: testCase.expectStatus}
			result, err := ProbeLink(link, 2*time.Second)
			if err != nil {
				t.Fatalf("探测失败：%v", err)
			}
			if result.Online() != testCase.online {
				t.Fatalf("online = %v，想要 %v（%+v）", result.Online(), testCase.online, result)
			}
			if result.Detail == nil || result.Detail.Key != testCase.key {
				t.Fatalf("详情键 = %+v，想要 %q", result.Detail, testCase.key)
			}
		})
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	target := server.URL
	server.Close()
	result, err := ProbeLink(Link{Name: "站点", URL: target, ExpectStatus: 200}, time.Second)
	if err != nil {
		t.Fatalf("连不上不该算错误：%v", err)
	}
	if result.Online() || result.Detail == nil || result.Detail.Key != i18n.KeyDetailLinkFailed {
		t.Fatalf("关掉的站点应该算不通：%+v", result)
	}
}

func TestProbeServiceTCP(t *testing.T) {
	listener := listenTCP(t)
	host, port := splitAddress(t, listener.Addr().String())
	result, err := ProbeService(Service{Name: "tcp", Host: host, Port: port, Protocol: ProtocolTCP}, time.Second)
	if err != nil {
		t.Fatalf("探测失败：%v", err)
	}
	if !result.Online() || result.Detail.Key != i18n.KeyDetailTCPOK {
		t.Fatalf("结果不对：%+v", result)
	}
}

// 通用 udp 是「发配置里的载荷、收到任何回包算通」：载荷一个字节都不能省，
// 发零长度数据报谁都答不上（线上三个游戏服就是因为这个全判离线）。
func TestProbeServiceUDP(t *testing.T) {
	received := make(chan []byte, 1)
	host, port := replyUDP(t, received, []byte("pong"))
	result, err := ProbeService(Service{Name: "udp", Host: host, Port: port, Protocol: ProtocolUDP, Payload: []byte("ping")}, time.Second)
	if err != nil {
		t.Fatalf("探测失败：%v", err)
	}
	if !result.Online() || result.Detail.Key != i18n.KeyDetailUDPBytes {
		t.Fatalf("结果不对：%+v", result)
	}
	select {
	case sent := <-received:
		if string(sent) != "ping" {
			t.Fatalf("发出去的载荷 = %q，想要 ping", sent)
		}
	default:
		t.Fatal("服务端没收到任何数据报")
	}
}

func TestProbeServiceUDPTimeout(t *testing.T) {
	packet, err := net.ListenPacket("udp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("起不了 UDP：%v", err)
	}
	defer packet.Close()
	host, port := splitAddress(t, packet.LocalAddr().String())
	result, err := ProbeService(Service{Name: "udp", Host: host, Port: port, Protocol: ProtocolUDP, Payload: []byte("ping")}, 100*time.Millisecond)
	if err != nil {
		t.Fatalf("探测失败：%v", err)
	}
	if result.Online() || result.Detail.Key != i18n.KeyDetailUDPNoReply {
		t.Fatalf("没人回话应该算不通：%+v", result)
	}
}

// A2S 只认 0xFFFFFFFF + I/A/E 开头；端口上蹲着的若是别的服务，回包不能当真。
func TestProbeServiceA2S(t *testing.T) {
	host, port := replyUDP(t, nil, []byte("\xff\xff\xff\xffIhello"))
	result, err := ProbeService(Service{Name: "a2s", Host: host, Port: port, Protocol: ProtocolA2S}, time.Second)
	if err != nil {
		t.Fatalf("探测失败：%v", err)
	}
	if !result.Online() || result.Detail.Key != i18n.KeyDetailA2SOK || result.Method != ProtocolA2S {
		t.Fatalf("A2S 结果不对：%+v", result)
	}

	// 满员服务器的分片回包（0xFFFFFFFE 开头）也算应答
	host, port = replyUDP(t, nil, []byte("\xff\xff\xff\xfe\x02split"))
	result, err = ProbeService(Service{Name: "a2s", Host: host, Port: port, Protocol: ProtocolA2S}, time.Second)
	if err != nil {
		t.Fatalf("探测失败：%v", err)
	}
	if !result.Online() {
		t.Fatalf("分片回包也算 A2S 应答：%+v", result)
	}

	host, port = replyUDP(t, nil, []byte("hello"))
	result, err = ProbeService(Service{Name: "a2s", Host: host, Port: port, Protocol: ProtocolA2S}, time.Second)
	if err != nil {
		t.Fatalf("探测失败：%v", err)
	}
	if result.Online() || result.Detail.Key != i18n.KeyDetailUDPBadReply {
		t.Fatalf("不是 A2S 的回包该算不通：%+v", result)
	}
}

// Q3 家族（Quake3 / Warfork）回 0xFFFFFFFF + "\ninfoResponse"。
func TestProbeServiceQ3(t *testing.T) {
	host, port := replyUDP(t, nil, []byte("\xff\xff\xff\xffinfoResponse\n\\hostname\\wf"))
	result, err := ProbeService(Service{Name: "q3", Host: host, Port: port, Protocol: ProtocolQ3}, time.Second)
	if err != nil {
		t.Fatalf("探测失败：%v", err)
	}
	if !result.Online() || result.Detail.Key != i18n.KeyDetailQ3OK || result.Method != ProtocolQ3 {
		t.Fatalf("Q3 结果不对：%+v", result)
	}

	host, port = replyUDP(t, nil, []byte("hello"))
	result, err = ProbeService(Service{Name: "q3", Host: host, Port: port, Protocol: ProtocolQ3}, time.Second)
	if err != nil {
		t.Fatalf("探测失败：%v", err)
	}
	if result.Online() || result.Detail.Key != i18n.KeyDetailUDPBadReply {
		t.Fatalf("不是 Q3 的回包该算不通：%+v", result)
	}
}

func TestFaviconFetchCachesNegativeResult(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.NotFound(w, r)
	}))
	defer server.Close()
	cache := NewFaviconCache()
	if found := cache.fetch(server.URL); found != nil {
		t.Fatalf("没有图标时应该返回 nil，拿到 %q", *found)
	}
	// 失败结果也要进缓存，不然每轮探测都去打人家站点
	cache.entries[server.URL] = nil
	if found := cache.For(server.URL); found != nil {
		t.Fatalf("缓存了 nil 之后也该返回 nil，拿到 %q", *found)
	}
	if inflight := len(cache.inflight); inflight != 0 {
		t.Fatalf("命中缓存不该再发起抓取，in-flight = %d", inflight)
	}
}

// For 不能阻塞：后台抓完之前先给 nil，抓完自然进缓存。
func TestFaviconForIsAsync(t *testing.T) {
	release := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			<-release
			w.Write([]byte(`<link rel="icon" href="/icon.svg">`))
			return
		}
		http.NotFound(w, r)
	}))
	defer server.Close()
	var releaseOnce sync.Once
	releaseNow := func() { releaseOnce.Do(func() { close(release) }) }
	defer releaseNow()

	cache := NewFaviconCache()
	started := time.Now()
	if found := cache.For(server.URL); found != nil {
		t.Fatalf("第一次调用应该先给 nil，拿到 %q", *found)
	}
	if elapsed := time.Since(started); elapsed > 200*time.Millisecond {
		t.Fatalf("For 不该等抓取完成，花了 %v", elapsed)
	}
	releaseNow()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if found := cache.For(server.URL); found != nil {
			if *found != server.URL+"/icon.svg" {
				t.Fatalf("图标地址 = %q", *found)
			}
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatal("抓完的图标没有进缓存")
}

func TestFaviconFetchReadsLinkTag(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			w.Write([]byte(`<html><head><link rel="icon" href="/static/icon.svg"></head></html>`))
			return
		}
		http.NotFound(w, r)
	}))
	defer server.Close()
	found := NewFaviconCache().fetch(server.URL)
	if found == nil || *found != server.URL+"/static/icon.svg" {
		t.Fatalf("图标地址 = %v", found)
	}
}

func listenTCP(t *testing.T) net.Listener {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("起不了监听：%v", err)
	}
	t.Cleanup(func() { listener.Close() })
	return listener
}

func echoUDP(t *testing.T) (string, int) {
	t.Helper()
	packet, err := net.ListenPacket("udp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("起不了 UDP：%v", err)
	}
	t.Cleanup(func() { packet.Close() })
	go func() {
		buf := make([]byte, 2048)
		for {
			read, from, err := packet.ReadFrom(buf)
			if err != nil {
				return
			}
			packet.WriteTo(buf[:read], from)
		}
	}()
	return splitAddress(t, packet.LocalAddr().String())
}

// replyUDP 起一个 UDP 服务：收到任何包都回固定内容；received 非空时把收到的包投进去。
func replyUDP(t *testing.T, received chan<- []byte, reply []byte) (string, int) {
	t.Helper()
	packet, err := net.ListenPacket("udp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("起不了 UDP：%v", err)
	}
	t.Cleanup(func() { packet.Close() })
	go func() {
		buf := make([]byte, 2048)
		for {
			read, from, err := packet.ReadFrom(buf)
			if err != nil {
				return
			}
			if received != nil {
				select {
				case received <- append([]byte(nil), buf[:read]...):
				default:
				}
			}
			if _, err := packet.WriteTo(reply, from); err != nil {
				return
			}
		}
	}()
	return splitAddress(t, packet.LocalAddr().String())
}

func splitAddress(t *testing.T, address string) (string, int) {
	t.Helper()
	host, rawPort, err := net.SplitHostPort(address)
	if err != nil {
		t.Fatalf("地址不对：%v", err)
	}
	port, err := strconv.Atoi(rawPort)
	if err != nil {
		t.Fatalf("端口不对：%v", err)
	}
	return host, port
}
