package core

import (
	"testing"

	"github.com/hm-service/scope-status/i18n"
)

func serviceStatuses(categories []string, online []bool) []ServiceStatus {
	statuses := make([]ServiceStatus, 0, len(categories))
	for index, category := range categories {
		statuses = append(statuses, ServiceStatus{
			Service: Service{Name: category, Category: category},
			Online:  online[index],
		})
	}
	return statuses
}

func TestGroupServicesOrderAndCounts(t *testing.T) {
	source := &Source{Categories: []Category{
		{ID: "server", LabelKey: i18n.KeyCategoryServer, Order: 2},
		{ID: "peer", LabelKey: i18n.KeyCategoryOther, Order: 1},
	}}
	groups := GroupServices(source, serviceStatuses(
		[]string{"peer", "server", "peer", "peer"},
		[]bool{true, false, false, true},
	))
	if len(groups) != 2 {
		t.Fatalf("分组数 = %d", len(groups))
	}
	if groups[0].Category.ID != "peer" || groups[0].Total != 3 || groups[0].Online != 2 {
		t.Fatalf("第一组不对：%+v", groups[0])
	}
	if len(groups[0].Members) != 3 || groups[0].Members[0] != 0 || groups[0].Members[2] != 3 {
		t.Fatalf("成员下标不对：%+v", groups[0].Members)
	}
	if groups[1].Category.ID != "server" || groups[1].Online != 0 {
		t.Fatalf("第二组不对：%+v", groups[1])
	}
}

func TestGroupServicesUndefinedCategory(t *testing.T) {
	source := &Source{}
	groups := GroupServices(source, serviceStatuses([]string{"nas"}, []bool{true}))
	if len(groups) != 1 {
		t.Fatalf("分组数 = %d", len(groups))
	}
	if groups[0].Category.Render(i18n.Zh) != "NAS / 存储" || groups[0].Category.Order != 50 {
		t.Fatalf("没声明的分类应该落到内置名字：%+v", groups[0].Category)
	}
}

func TestSummary(t *testing.T) {
	summary := NewSummary(5, 2)
	if summary.Total != 5 || summary.Online != 2 || summary.Offline != 3 {
		t.Fatalf("概览不对：%+v", summary)
	}
}

func TestSnapshotTitle(t *testing.T) {
	withTitle := &Snapshot{Title: "我的看板"}
	if got := withTitle.TitleText(i18n.En); got != "我的看板" {
		t.Fatalf("配置写了 title 就该用它：%q", got)
	}
	fallback := &Snapshot{TitleKey: i18n.KeyAppTitle}
	if got := fallback.TitleText(i18n.En); got != "Scope Status" {
		t.Fatalf("默认标题的英文 = %q", got)
	}
	empty := &Snapshot{}
	if got := empty.TitleText(i18n.Zh); got != "Scope Status" {
		t.Fatalf("没键时的默认标题 = %q", got)
	}
}
