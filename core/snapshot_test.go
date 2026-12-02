package core

import (
	"testing"

	"github.com/hm-service/scope-status/i18n"
)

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
