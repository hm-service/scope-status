package app

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"time"

	"github.com/hm-service/scope-status/core"
	"github.com/hm-service/scope-status/store"
)

type flight struct {
	done     chan struct{}
	snapshot *core.Snapshot
	err      error
}

// Monitor 并发探测所有条目，把结果放一份共享快照里。
type Monitor struct {
	mu             sync.RWMutex
	source         *core.Source
	sourcePath     string
	streamInterval time.Duration
	snapshot       *core.Snapshot
	reloadCount    int
	lastDurationMs float64
	favicons       *core.FaviconCache

	flightMu sync.Mutex
	flight   *flight
}

func NewMonitor(source *core.Source, sourcePath string, streamInterval time.Duration) *Monitor {
	return &Monitor{
		source:         source,
		sourcePath:     sourcePath,
		streamInterval: max(0, streamInterval),
		favicons:       core.NewFaviconCache(),
	}
}

func (m *Monitor) Source() *core.Source {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.source
}

func (m *Monitor) SourcePath() string { return m.sourcePath }

func (m *Monitor) StreamInterval() time.Duration { return m.streamInterval }

func (m *Monitor) ReloadCount() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.reloadCount
}

func (m *Monitor) LastDurationMs() float64 {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.lastDurationMs
}

func (m *Monitor) Current() *core.Snapshot {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.snapshot
}

// Snapshot 返回共享快照；还没有快照时返回 nil（HTTP 层回 204）。
//
// 有定时探测循环时快照一直算新，请求恒定时间返回；STREAM_INTERVAL=0 时才按需探一次。
func (m *Monitor) Snapshot(force bool) (*core.Snapshot, bool, error) {
	if !force && m.streamInterval > 0 {
		if current := m.Current(); current != nil {
			return current, true, nil
		}
		return nil, false, nil
	}
	snapshot, err := m.Refresh()
	if err != nil {
		return nil, false, err
	}
	return snapshot, false, nil
}

// Refresh 探一次，更新共享快照并推给所有订阅者；同一时刻的并发调用共用一次探测。
func (m *Monitor) Refresh() (*core.Snapshot, error) {
	m.flightMu.Lock()
	if running := m.flight; running != nil {
		m.flightMu.Unlock()
		<-running.done
		return running.snapshot, running.err
	}
	running := &flight{done: make(chan struct{})}
	m.flight = running
	m.flightMu.Unlock()

	snapshot, err := m.collect(m.Source())

	m.mu.Lock()
	if err == nil {
		m.snapshot = snapshot
		m.lastDurationMs = snapshot.DurationMs
	}
	m.mu.Unlock()

	running.snapshot, running.err = snapshot, err
	close(running.done)
	m.flightMu.Lock()
	if m.flight == running {
		m.flight = nil
	}
	m.flightMu.Unlock()

	if err != nil {
		return nil, err
	}
	return snapshot, nil
}

// Reload 重读数据目录里的配置，并按新配置立刻探一轮；两件事都成功才换配置。
//
// 解析失败或探测失败都保持旧配置、旧快照继续生效——不能出现「回了 500，状态却已经变了」：
// 用户看到报错，看板却空了，也没法判断现在生效的是哪一份配置。
func (m *Monitor) Reload() (*core.Source, *core.Snapshot, error) {
	source, err := store.LoadSource(m.sourcePath)
	if err != nil {
		return nil, nil, err
	}
	// 与正在跑的那一轮串行：否则旧配置的探测可能在我们换完配置之后才把快照写回去
	m.flightMu.Lock()
	if running := m.flight; running != nil {
		m.flightMu.Unlock()
		<-running.done
		m.flightMu.Lock()
	}
	snapshot, probeErr := m.collect(source)
	m.flightMu.Unlock()
	if probeErr != nil {
		return nil, nil, probeErr
	}

	m.mu.Lock()
	m.source = source
	m.snapshot = snapshot
	m.lastDurationMs = snapshot.DurationMs
	m.reloadCount++
	m.mu.Unlock()
	return source, snapshot, nil
}

// Stream 恒定节奏地探测；STREAM_INTERVAL<=0 时由 HTTP 请求按需触发，这里直接返回。
//
// 一轮探测整体失败（比如配置里某个域名解析不了）只记一条日志，不结束循环：
// 循环一停快照就停在旧值，问题会被藏起来。
func (m *Monitor) Stream(ctx context.Context) {
	if m.streamInterval <= 0 {
		return
	}
	if _, err := m.Refresh(); err != nil {
		logProbeFailure(err)
	}
	ticker := time.NewTicker(m.streamInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if _, err := m.Refresh(); err != nil {
				logProbeFailure(err)
			}
		}
	}
}

func logProbeFailure(err error) {
	var business *core.Error
	if errors.As(err, &business) {
		slog.Error("stream loop stopped", "key", string(business.Key), "args", business.Args, "status", business.Status)
		return
	}
	slog.Error("stream loop stopped", "error", err.Error())
}

// collect 把服务与网站一起丢进有界的并发池：总耗时约等于最慢的那一个探测。
func (m *Monitor) collect(source *core.Source) (*core.Snapshot, error) {
	started := time.Now()
	probe := source.Probe

	serviceResults := make([]core.ProbeResult, len(source.Services))
	linkResults := make([]core.ProbeResult, len(source.Links))

	semaphore := make(chan struct{}, max(1, probe.Concurrency))
	var wait sync.WaitGroup
	var collectErr error
	var errMu sync.Mutex

	run := func(task func() error) {
		wait.Add(1)
		go func() {
			defer wait.Done()
			semaphore <- struct{}{}
			defer func() { <-semaphore }()
			if err := task(); err != nil {
				errMu.Lock()
				if collectErr == nil {
					collectErr = err
				}
				errMu.Unlock()
			}
		}()
	}

	for index, service := range source.Services {
		run(func() error {
			result, err := core.ProbeService(service, probe.Timeout)
			if err != nil {
				return err
			}
			serviceResults[index] = result
			return nil
		})
	}
	for index, link := range source.Links {
		run(func() error {
			result, err := core.ProbeLink(link, 5*time.Second)
			if err != nil {
				return err
			}
			linkResults[index] = result
			return nil
		})
	}
	wait.Wait()
	if collectErr != nil {
		return nil, collectErr
	}

	services := make([]core.ServiceStatus, len(source.Services))
	servicesOnline := 0
	for index, service := range source.Services {
		result := serviceResults[index]
		status := core.ServiceStatus{
			Service:   service,
			Online:    result.Online(),
			LatencyMs: result.LatencyMs,
			Detail:    result.Detail,
			Status:    result.Status,
		}
		if status.Online {
			servicesOnline++
		}
		services[index] = status
	}

	links := make([]core.LinkStatus, len(source.Links))
	linksOnline := 0
	for index, link := range source.Links {
		result := linkResults[index]
		status := core.LinkStatus{
			Link:       link,
			Online:     result.Online(),
			LatencyMs:  result.LatencyMs,
			Detail:     result.Detail,
			Status:     result.Status,
			FaviconURL: m.favicons.For(link.URL),
		}
		if status.Online {
			linksOnline++
		}
		links[index] = status
	}

	return &core.Snapshot{
		Title:           source.Title,
		TitleKey:        source.TitleKey,
		GeneratedAt:     time.Now(),
		DurationMs:      float64(time.Since(started).Microseconds()) / 1000,
		Reloadable:      m.sourcePath != "",
		ReloadCount:     m.ReloadCount(),
		StreamInterval:  m.streamInterval.Seconds(),
		Services:        services,
		ServicesGroups:  core.GroupServices(source, services),
		ServicesSummary: core.NewSummary(len(services), servicesOnline),
		Links:           links,
		LinksSummary:    core.NewSummary(len(links), linksOnline),
	}, nil
}
