package store

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/hm-service/scope-status/core"
	"github.com/hm-service/scope-status/i18n"
)

func newStore(t *testing.T, maxUpload int64) *MessageStore {
	t.Helper()
	store := NewMessageStore(filepath.Join(t.TempDir(), "messages"), maxUpload)
	if err := store.Ensure(); err != nil {
		t.Fatalf("建目录失败：%v", err)
	}
	return store
}

func errorKey(t *testing.T, err error) i18n.Key {
	t.Helper()
	var business *core.Error
	if !errors.As(err, &business) {
		t.Fatalf("想要带文案键的业务错误，拿到 %v", err)
	}
	return business.Key
}

func create(t *testing.T, store *MessageStore, text string, refs []AttachmentRef) *core.Message {
	t.Helper()
	message, err := store.Create("标题", text, refs, time.Now())
	if err != nil {
		t.Fatalf("建消息失败：%v", err)
	}
	return message
}

func TestCreateListAndOrder(t *testing.T) {
	store := newStore(t, 1024)
	first := create(t, store, "第一条", nil)
	time.Sleep(2 * time.Millisecond)
	second := create(t, store, "第二条", nil)

	messages, err := store.List()
	if err != nil {
		t.Fatalf("列表失败：%v", err)
	}
	if len(messages) != 2 {
		t.Fatalf("消息数 = %d", len(messages))
	}
	if messages[0].ID != second.ID || messages[1].ID != first.ID {
		t.Fatalf("应该新的在前：%s / %s", messages[0].ID, messages[1].ID)
	}
	if !strings.HasPrefix(messages[0].ID, core.MessagePrefix) {
		t.Fatalf("id 形状不对：%q", messages[0].ID)
	}
}

func TestCreateValidation(t *testing.T) {
	store := newStore(t, 1024)
	if key := errorKey(t, mustErr(store.Create("   ", "正文", nil, time.Now()))); key != i18n.KeyMessageTitleRequired {
		t.Fatalf("空标题的错误键 = %q", key)
	}
	if _, err := store.Create("只有标题", "", nil, time.Now()); err != nil {
		t.Fatalf("只有标题的公告应该允许：%v", err)
	}
	refs := []AttachmentRef{{SHA256: strings.Repeat("a", 64), Name: "a.txt"}}
	if key := errorKey(t, mustErr(store.Create("标题", "x", refs, time.Now()))); key != i18n.KeyMessageFileNotInPool {
		t.Fatalf("池子里没有的附件应该被拒：%q", key)
	}
}

func TestUpdateAndDelete(t *testing.T) {
	store := newStore(t, 1024)
	message := create(t, store, "原文", nil)

	updated, err := store.Update(message.ID, nil, ptr("改过了"), nil, false, 1234)
	if err != nil {
		t.Fatalf("改失败：%v", err)
	}
	if updated.Text != "改过了" || updated.UpdatedAt == nil || *updated.UpdatedAt != 1234 {
		t.Fatalf("改的结果不对：%+v", updated)
	}
	if _, err := store.Update(message.ID, nil, ptr(""), nil, true, 1234); err != nil {
		t.Fatalf("清空正文应该允许（标题还在）：%v", err)
	}

	if _, err := store.Delete(message.ID); err != nil {
		t.Fatalf("删失败：%v", err)
	}
	if key := errorKey(t, mustErr(store.Get(message.ID))); key != i18n.KeyMessageDeleted {
		t.Fatalf("删掉后应该 404：%q", key)
	}
	messages, err := store.List()
	if err != nil {
		t.Fatalf("列表失败：%v", err)
	}
	if len(messages) != 0 {
		t.Fatalf("删掉的消息不该在列表里：%+v", messages)
	}
}

// 回归（P0）：编辑与删除并发时，两个请求都成功，但删除必须作数。
// 之前 Update 先把整份 json 读进内存、改完再整份写回，中途 Delete 写的 isDeleted 会被覆盖掉：
// 消息复活，而附件已经被 Sweep 回收——池子按内容寻址，删了不可恢复。
func TestConcurrentUpdateAndDeleteKeepsDeletion(t *testing.T) {
	store := newStore(t, 1<<20)
	attachment, err := store.SaveFile("a.txt", strings.NewReader("attachment body"), -1)
	if err != nil {
		t.Fatalf("上传失败：%v", err)
	}
	message := create(t, store, "原文", []AttachmentRef{{SHA256: attachment.SHA256, Name: attachment.Name}})

	// 大正文把「读进来」和「写回去」之间的窗口拉宽；加锁之后这个窗口里不存在别的写入者
	huge := strings.Repeat("x", 4<<20)
	start := make(chan struct{})
	updateDone := make(chan error, 1)
	deleteDone := make(chan error, 1)
	go func() {
		<-start
		_, err := store.Update(message.ID, nil, &huge, nil, false, 1)
		updateDone <- err
	}()
	go func() {
		<-start
		_, err := store.Delete(message.ID)
		deleteDone <- err
	}()
	close(start)
	if err := <-deleteDone; err != nil {
		t.Fatalf("删除不该失败：%v", err)
	}
	if err := <-updateDone; err != nil && errorKey(t, err) != i18n.KeyMessageDeleted {
		t.Fatalf("并发编辑只允许成功或「已删除」，实际 %v", err)
	}

	// 谁先谁后都行，但结果必须一致：要么消息还在（编辑先、删除失败不可能——删除不会失败），
	// 要么消息已被删除。删除发生在后面时必须留下「已删除」，不能复活。
	messages, err := store.List()
	if err != nil {
		t.Fatalf("列表失败：%v", err)
	}
	if len(messages) != 0 {
		t.Fatalf("删除与编辑并发后消息复活了：%+v", messages)
	}
}

// 删除只回收没人引用的附件：还有别的消息引用着就得留着。
func TestDeleteSweepsOnlyUnreferencedFiles(t *testing.T) {
	store := newStore(t, 1024)
	body := strings.NewReader("shared content")
	attachment, err := store.SaveFile("共享.txt", body, 14)
	if err != nil {
		t.Fatalf("上传失败：%v", err)
	}
	refs := []AttachmentRef{{SHA256: attachment.SHA256, Name: attachment.Name}}
	first := create(t, store, "", refs)
	second := create(t, store, "", refs)

	removed, err := store.Delete(first.ID)
	if err != nil {
		t.Fatalf("删失败：%v", err)
	}
	if len(removed) != 0 {
		t.Fatalf("还有消息引用着，不该回收：%v", removed)
	}
	if _, err := os.Stat(store.FilesDir() + "/" + attachment.SHA256); err != nil {
		t.Fatalf("附件不该被删掉：%v", err)
	}

	removed, err = store.Delete(second.ID)
	if err != nil {
		t.Fatalf("删失败：%v", err)
	}
	if len(removed) != 1 || removed[0] != attachment.SHA256 {
		t.Fatalf("没人引用了就该回收：%v", removed)
	}
	stats, err := store.Stats()
	if err != nil {
		t.Fatalf("统计失败：%v", err)
	}
	if stats.Files != 0 || stats.FileBytes != 0 || stats.Live != 0 || stats.Deleted != 2 {
		t.Fatalf("统计不对：%+v", stats)
	}
}

func TestSaveFileDedupesAndLimits(t *testing.T) {
	store := newStore(t, 16)
	first, err := store.SaveFile("a.txt", strings.NewReader("hello attachment"), 16)
	if err != nil {
		t.Fatalf("上传失败：%v", err)
	}
	second, err := store.SaveFile("b.txt", strings.NewReader("hello attachment"), 16)
	if err != nil {
		t.Fatalf("上传失败：%v", err)
	}
	if first.SHA256 != second.SHA256 || first.Name == second.Name {
		t.Fatalf("内容寻址没生效：%+v / %+v", first, second)
	}
	entries, err := os.ReadDir(store.FilesDir())
	if err != nil {
		t.Fatalf("读目录失败：%v", err)
	}
	if len(entries) != 1 {
		t.Fatalf("同样内容只该留一份：%v", entries)
	}
	if first.Size != 16 {
		t.Fatalf("大小 = %d", first.Size)
	}

	if key := errorKey(t, mustErr(store.SaveFile("c.txt", strings.NewReader("x"), 17))); key != i18n.KeyMessageDeclaredTooBig {
		t.Fatalf("声明的大小超限应该被拒：%q", key)
	}
	if key := errorKey(t, mustErr(store.SaveFile("c.txt", strings.NewReader(strings.Repeat("x", 17)), -1))); key != i18n.KeyMessageFileTooBig {
		t.Fatalf("边写边超限应该被拒：%q", key)
	}
	entries, err = os.ReadDir(store.FilesDir())
	if err != nil {
		t.Fatalf("读目录失败：%v", err)
	}
	if len(entries) != 1 {
		t.Fatalf("超限的中途文件要清掉：%v", entries)
	}
}

func TestReadFile(t *testing.T) {
	store := newStore(t, 1024)
	attachment, err := store.SaveFile("报告.txt", strings.NewReader("正文内容"), -1)
	if err != nil {
		t.Fatalf("上传失败：%v", err)
	}
	message := create(t, store, "", []AttachmentRef{{SHA256: attachment.SHA256, Name: "报告.txt"}})

	path, name, err := store.ReadFile(message.ID, attachment.SHA256)
	if err != nil {
		t.Fatalf("下载失败：%v", err)
	}
	if name != "报告.txt" || filepath.Base(path) != attachment.SHA256 {
		t.Fatalf("下载信息不对：%q / %q", path, name)
	}
	if key := errorKey(t, mustErr2(store.ReadFile(message.ID, "not-a-sha"))); key != i18n.KeyMessageSHAFormat {
		t.Fatalf("sha 不合法：%q", key)
	}
	if key := errorKey(t, mustErr2(store.ReadFile(message.ID, strings.Repeat("b", 64)))); key != i18n.KeyMessageNotReferenced {
		t.Fatalf("没引用过的附件：%q", key)
	}
	if err := os.Remove(path); err != nil {
		t.Fatalf("删附件失败：%v", err)
	}
	if key := errorKey(t, mustErr2(store.ReadFile(message.ID, attachment.SHA256))); key != i18n.KeyMessageFileGone {
		t.Fatalf("附件没了：%q", key)
	}
}

func TestBrokenMessageFiles(t *testing.T) {
	cases := []struct {
		name string
		body string
		key  i18n.Key
	}{
		{"不是 JSON", "{", i18n.KeyMessageBrokenFile},
		{"顶层不是对象", "[]", i18n.KeyMessageFileNotObject},
		{"缺 text", `{"isDeleted":false,"attachments":[]}`, i18n.KeyMessageFileFields},
		{"缺 isDeleted", `{"text":"x","attachments":[]}`, i18n.KeyMessageFileFields},
		{"attachments 不是数组", `{"text":"x","isDeleted":false,"attachments":null}`, i18n.KeyMessageFileAtts},
		{"附件条目不对", `{"text":"x","isDeleted":false,"attachments":[{"sha256":"x"}]}`, i18n.KeyMessageFileAttEntry},
		{"updatedAt 不是整数", `{"text":"x","isDeleted":false,"updatedAt":"now","attachments":[]}`, i18n.KeyMessageFileUpdatedAt},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			store := newStore(t, 1024)
			id := "message-2026-10-12-23-30-54-0852-abc123"
			if err := os.WriteFile(filepath.Join(store.Root(), id+core.MessageSuffix), []byte(testCase.body), 0o600); err != nil {
				t.Fatalf("写文件失败：%v", err)
			}
			_, err := store.List()
			if err == nil {
				t.Fatal("坏文件必须报错，不能跳过")
			}
			if key := errorKey(t, err); key != testCase.key {
				t.Fatalf("错误键 = %q，想要 %q（%v）", key, testCase.key, err)
			}
		})
	}
}

func TestPermissions(t *testing.T) {
	store := newStore(t, 1024)
	message := create(t, store, "x", nil)
	for _, path := range []string{store.Root(), store.FilesDir()} {
		info, err := os.Stat(path)
		if err != nil {
			t.Fatalf("stat 失败：%v", err)
		}
		if info.Mode().Perm() != 0o700 {
			t.Fatalf("%s 权限 = %v，想要 0700", path, info.Mode().Perm())
		}
	}
	info, err := os.Stat(filepath.Join(store.Root(), message.ID+core.MessageSuffix))
	if err != nil {
		t.Fatalf("stat 失败：%v", err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("消息文件权限 = %v，想要 0600", info.Mode().Perm())
	}
}

func TestLoadSource(t *testing.T) {
	dir := t.TempDir()
	if _, err := LoadSource(filepath.Join(dir, "nope.yaml")); err == nil {
		t.Fatal("配置文件不在应该报错")
	} else if key := errorKey(t, err); key != i18n.KeyConfigMissing {
		t.Fatalf("错误键 = %q", key)
	}
	path := filepath.Join(dir, "source.yaml")
	if err := os.WriteFile(path, []byte("services:\n  - name: MC\n    host: 10.0.0.9\n    port: 25565\n    protocol: tcp\n"), 0o600); err != nil {
		t.Fatalf("写文件失败：%v", err)
	}
	source, err := LoadSource(path)
	if err != nil {
		t.Fatalf("加载失败：%v", err)
	}
	if len(source.Services) != 1 {
		t.Fatalf("services = %d", len(source.Services))
	}
}

func ptr(value string) *string { return &value }

func mustErr[T any](_ T, err error) error { return err }

func mustErr2[T any, U any](_ T, _ U, err error) error { return err }
