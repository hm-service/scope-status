package api

import (
	"time"

	"github.com/hm-service/scope-status/core"
	"github.com/hm-service/scope-status/i18n"
)

type serviceView struct {
	Name       string          `json:"name"`
	Host       string          `json:"host"`
	Port       int             `json:"port"`
	Address    string          `json:"address"`
	Protocol   string          `json:"protocol"`
	FastCopy   *string         `json:"fastCopy"`
	Category   string          `json:"category"`
	Properties core.Properties `json:"properties"`
	Online     bool            `json:"online"`
	LatencyMs  *float64        `json:"latencyMs"`
	Detail     *string         `json:"detail"`
	Method     string          `json:"method"`
	Status     string          `json:"status"`
}

type linkView struct {
	Name         string          `json:"name"`
	URL          string          `json:"url"`
	ProbeURL     string          `json:"probeUrl"`
	ExpectStatus int             `json:"expectStatus"`
	Properties   core.Properties `json:"properties"`
	Online       bool            `json:"online"`
	LatencyMs    *float64        `json:"latencyMs"`
	Detail       *string         `json:"detail"`
	Status       string          `json:"status"`
	FaviconURL   *string         `json:"faviconUrl"`
}

type snapshotView struct {
	Title       string        `json:"title"`
	GeneratedAt string        `json:"generatedAt"`
	Reloadable  bool          `json:"reloadable"`
	ReloadCount int           `json:"reloadCount"`
	Services    []serviceView `json:"services"`
	Links       []linkView    `json:"links"`
}

// SnapshotView 把快照转成前端消费的形状：文案在这里按请求的语言渲染。
func SnapshotView(snapshot *core.Snapshot, lang i18n.Lang) any {
	services := make([]serviceView, 0, len(snapshot.Services))
	for _, service := range snapshot.Services {
		services = append(services, serviceView{
			Name:       service.Service.Name,
			Host:       service.Service.Host,
			Port:       service.Service.Port,
			Address:    service.Service.Endpoint(),
			Protocol:   service.Service.Protocol,
			FastCopy:   service.Service.FastCopy,
			Category:   service.Service.Category,
			Properties: service.Service.Properties,
			Online:     service.Online,
			LatencyMs:  service.LatencyMs,
			Detail:     detailText(service.Detail, lang),
			Method:     service.Service.Protocol,
			Status:     service.Status,
		})
	}

	links := make([]linkView, 0, len(snapshot.Links))
	for _, link := range snapshot.Links {
		links = append(links, linkView{
			Name:         link.Link.Name,
			URL:          link.Link.URL,
			ProbeURL:     link.Link.Target(),
			ExpectStatus: link.Link.ExpectStatus,
			Properties:   link.Link.Properties,
			Online:       link.Online,
			LatencyMs:    link.LatencyMs,
			Detail:       detailText(link.Detail, lang),
			Status:       link.Status,
			FaviconURL:   link.FaviconURL,
		})
	}

	return snapshotView{
		Title:       snapshot.TitleText(lang),
		GeneratedAt: snapshot.GeneratedAt.Format(time.RFC3339),
		Reloadable:  snapshot.Reloadable,
		ReloadCount: snapshot.ReloadCount,
		Services:    services,
		Links:       links,
	}
}

func detailText(detail *core.Text, lang i18n.Lang) *string {
	if detail == nil {
		return nil
	}
	text := detail.Render(lang)
	return &text
}
