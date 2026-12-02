package core

import (
	"bytes"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/hm-service/scope-status/i18n"
)

func errorKey(t *testing.T, err error) i18n.Key {
	t.Helper()
	var business *Error
	if !errors.As(err, &business) {
		t.Fatalf("想要带文案键的业务错误，拿到 %v", err)
	}
	return business.Key
}

func TestParseSourceFull(t *testing.T) {
	source, err := ParseSource("test.yaml", []byte(`
title: 领域状态
probe:
  timeout: 1.5
  concurrency: 2
services:
  - name: MC
    host: mc.example.com
    port: 25565
    protocol: a2s
    connect_cmd: mc mc.example.com
    properties:
      版本: 1.20
links:
  - name: 面板
    url: https://panel.example.com/
    probe_url: https://panel.example.com/healthz
    expect_status: 204
`))
	if err != nil {
		t.Fatalf("解析失败：%v", err)
	}
	if source.Title != "领域状态" {
		t.Fatalf("title = %q", source.Title)
	}
	if source.Probe.Timeout != 1500*time.Millisecond || source.Probe.Concurrency != 2 {
		t.Fatalf("probe 解析不对：%+v", source.Probe)
	}
	if len(source.Services) != 1 || source.Services[0].Protocol != ProtocolA2S || source.Services[0].ConnectCmd == nil {
		t.Fatalf("services 解析不对：%+v", source.Services)
	}
	if source.Services[0].Category != ServiceCategory {
		t.Fatalf("服务默认分类 = %q", source.Services[0].Category)
	}
	if len(source.Links) != 1 || source.Links[0].Target() != "https://panel.example.com/healthz" ||
		source.Links[0].ExpectStatus != 204 {
		t.Fatalf("links 解析不对：%+v", source.Links)
	}
	if source.Category(ServiceCategory).Render(i18n.Zh) != "服务" {
		t.Fatalf("分类组名 = %q", source.Category(ServiceCategory).Render(i18n.Zh))
	}
}

// properties 是有序的：写在前面的先显示。
func TestPropertiesKeepOrder(t *testing.T) {
	source, err := ParseSource("test.yaml", []byte(`
services:
  - name: MC
    host: 10.0.0.9
    port: 25565
    protocol: tcp
    properties:
      乙: 2
      甲: 1
`))
	if err != nil {
		t.Fatalf("解析失败：%v", err)
	}
	properties := source.Services[0].Properties
	if len(properties) != 2 || properties[0].Name != "乙" || properties[1].Name != "甲" {
		t.Fatalf("顺序被改了：%+v", properties)
	}
	body, err := json.Marshal(properties)
	if err != nil {
		t.Fatalf("序列化失败：%v", err)
	}
	if string(body) != `{"乙":"2","甲":"1"}` {
		t.Fatalf("序列化结果 = %s", body)
	}
}

func TestParseSourceErrors(t *testing.T) {
	cases := []struct {
		name string
		yaml string
		key  i18n.Key
	}{
		{"空文件", "", i18n.KeyConfigEmpty},
		{"顶层不是 mapping", "- 1\n- 2\n- 3\n", i18n.KeyConfigNotMapping},
		{"probe 不是对象", "probe: 5\n", i18n.KeyConfigProbeNotMapping},
		{"probe.timeout 不是数字", "probe:\n  timeout: soon\n", i18n.KeyConfigProbeTimeout},
		{"probe.timeout 是 0", "probe:\n  timeout: 0\n", i18n.KeyConfigProbeTimeoutRange},
		{"probe.timeout 是负数", "probe:\n  timeout: -1\n", i18n.KeyConfigProbeTimeoutRange},
		{"probe.timeout 太大", "probe:\n  timeout: 61\n", i18n.KeyConfigProbeTimeoutRange},
		{"services 不是数组", "services: 1\n", i18n.KeyConfigServicesNotList},
		{"服务缺 host", "services:\n  - name: MC\n    port: 25565\n", i18n.KeyConfigServiceHost},
		{"服务 port 越界", "services:\n  - name: MC\n    host: 10.0.0.9\n    port: 70000\n", i18n.KeyConfigServicePortRange},
		{"服务 protocol 不认识", "services:\n  - name: MC\n    host: 10.0.0.9\n    port: 25565\n    protocol: quic\n", i18n.KeyConfigServiceProtocol},
		{"服务 udp 没写 payload", "services:\n  - name: MC\n    host: 10.0.0.9\n    port: 25565\n    protocol: udp\n", i18n.KeyConfigServicePayloadMissing},
		{"服务 payload 不是十六进制", "services:\n  - name: MC\n    host: 10.0.0.9\n    port: 25565\n    protocol: udp\n    payload: zz\n", i18n.KeyConfigServicePayload},
		{"服务 payload 是空的", "services:\n  - name: MC\n    host: 10.0.0.9\n    port: 25565\n    protocol: udp\n    payload: \"  \"\n", i18n.KeyConfigServicePayload},
		{"a2s 不该写 payload", "services:\n  - name: MC\n    host: 10.0.0.9\n    port: 25565\n    protocol: a2s\n    payload: \"00\"\n", i18n.KeyConfigServicePayloadUnused},
		{"服务 category 类型不对", "services:\n  - name: MC\n    host: 10.0.0.9\n    port: 25565\n    protocol: tcp\n    category: [1]\n", i18n.KeyConfigCategoryType},
		{"properties 不是映射", "services:\n  - name: MC\n    host: 10.0.0.9\n    port: 25565\n    protocol: tcp\n    properties: [1]\n", i18n.KeyConfigPropsNotMapping},
		{"properties 值是对象", "services:\n  - name: MC\n    host: 10.0.0.9\n    port: 25565\n    protocol: tcp\n    properties:\n      甲:\n        乙: 1\n", i18n.KeyConfigPropNotScalar},
		{"重复字段", "services:\n  - name: MC\n    name: MD\n    host: 10.0.0.9\n    port: 25565\n    protocol: tcp\n", i18n.KeyConfigDuplicateKey},
		{"重复属性名", "services:\n  - name: MC\n    host: 10.0.0.9\n    port: 25565\n    protocol: tcp\n    properties:\n      甲: 1\n      甲: 2\n", i18n.KeyConfigDuplicateKey},
		{"links 不是数组", "links: 1\n", i18n.KeyConfigLinksNotList},
		{"link 缺 url", "links:\n  - name: 面板\n", i18n.KeyConfigLinkURL},
		{"link url 不对", "links:\n  - name: 面板\n    url: ftp://x/\n", i18n.KeyConfigLinkURLInvalid},
		{"link expect_status 类型不对", "links:\n  - name: 面板\n    url: https://x/\n    expect_status: x\n", i18n.KeyConfigLinkExpectStatus},
		{"link expect_status 越界", "links:\n  - name: 面板\n    url: https://x/\n    expect_status: 600\n", i18n.KeyConfigLinkExpectStatusRange},
		{"link expect_status 太小", "links:\n  - name: 面板\n    url: https://x/\n    expect_status: 99\n", i18n.KeyConfigLinkExpectStatusRange},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			_, err := ParseSource("test.yaml", []byte(testCase.yaml))
			if err == nil {
				t.Fatalf("想要报错，结果通过了")
			}
			if key := errorKey(t, err); key != testCase.key {
				t.Fatalf("错误键 = %q，想要 %q（%v）", key, testCase.key, err)
			}
		})
	}
}

// udp 的载荷是十六进制字节、允许空格分隔；a2s / q3 自带查询载荷，不写 payload。
func TestParseServicePayload(t *testing.T) {
	source, err := ParseSource("test.yaml", []byte(`
services:
  - name: 自定义
    host: 10.0.0.9
    port: 4000
    protocol: udp
    payload: "ff ff  00 01"
  - name: 引擎
    host: 10.0.0.9
    port: 27015
    protocol: q3
`))
	if err != nil {
		t.Fatalf("解析失败：%v", err)
	}
	if len(source.Services) != 2 {
		t.Fatalf("服务数 = %d", len(source.Services))
	}
	if payload := source.Services[0].Payload; !bytes.Equal(payload, []byte{0xff, 0xff, 0x00, 0x01}) {
		t.Fatalf("载荷 = %v", payload)
	}
	if engine := source.Services[1]; engine.Protocol != ProtocolQ3 || engine.Payload != nil {
		t.Fatalf("q3 不该带载荷：%+v", engine)
	}
}

// 分组：服务按 category 走内置名字与顺序，没声明的也补内置名字。
func TestUsedCategories(t *testing.T) {
	source, err := ParseSource("test.yaml", []byte(`
services:
  - name: MC
    host: 10.0.0.9
    port: 25565
    protocol: tcp
    category: nas
  - name: 面板
    host: 10.0.0.9
    port: 8080
    protocol: tcp
    category: friend
  - name: 游戏
    host: 10.0.0.9
    port: 27015
    protocol: tcp
`))
	if err != nil {
		t.Fatalf("解析失败：%v", err)
	}
	if len(source.Categories) != 3 {
		t.Fatalf("分类数 = %d：%+v", len(source.Categories), source.Categories)
	}
	// 顺序：friend(10) → service(40) → nas(50)
	if source.Categories[0].ID != "friend" || source.Categories[1].ID != "service" || source.Categories[2].ID != "nas" {
		t.Fatalf("分类顺序不对：%+v", source.Categories)
	}
	if source.Category("nas").Render(i18n.Zh) != "NAS / 存储" || source.Category("nas").Order != 50 {
		t.Fatalf("内置分类没补上：%+v", source.Category("nas"))
	}
	if source.Category(ServiceCategory).Render(i18n.En) != "Services" {
		t.Fatalf("服务默认分类的英文名 = %q", source.Category(ServiceCategory).Render(i18n.En))
	}
}

// 旧版（Python 原型）认过的别名一律不再认，别为它们留兼容分支。
func TestLegacyAliasesAreNotAccepted(t *testing.T) {
	source, err := ParseSource("test.yaml", []byte(`
links:
  - name: 面板
    url: https://panel.example.com/
    probeUrl: https://panel.example.com/healthz
    expectStatus: 204
services:
  - name: MC
    host: 10.0.0.9
    port: 25565
    protocol: tcp
    connectCmd: mc 10.0.0.9
`))
	if err != nil {
		t.Fatalf("解析失败：%v", err)
	}
	if len(source.Links) != 1 || source.Links[0].ProbeURL != nil || source.Links[0].ExpectStatus != 200 {
		t.Fatalf("probeUrl / expectStatus 这两个别名不该被认：%+v", source.Links)
	}
	if len(source.Services) != 1 || source.Services[0].ConnectCmd != nil {
		t.Fatalf("connectCmd 这个别名不该被认：%+v", source.Services)
	}

	// categories 块也取消了：写了也不再认（用 category 分组）
	withCategories, err := ParseSource("test.yaml", []byte(`
categories:
  - id: 朋友
    label: 自定义组名
    order: 1
services:
  - name: MC
    host: 10.0.0.9
    port: 25565
    protocol: tcp
    category: friend
`))
	if err != nil {
		t.Fatalf("解析失败：%v", err)
	}
	if withCategories.Category("friend").Render(i18n.Zh) != "朋友" {
		t.Fatalf("categories 块不该再生效：%q", withCategories.Category("friend").Render(i18n.Zh))
	}
}

func TestProbeDefaultsAndClamp(t *testing.T) {
	source, err := ParseSource("test.yaml", []byte("probe:\n  concurrency: 0\n"))
	if err != nil {
		t.Fatalf("解析失败：%v", err)
	}
	if source.Probe.Timeout != 2*time.Second {
		t.Fatalf("probe 默认值不对：%+v", source.Probe)
	}
	if source.Probe.Concurrency != 1 {
		t.Fatalf("probe 没被夹到 1：%+v", source.Probe)
	}
}

func TestHostOf(t *testing.T) {
	cases := map[string]string{
		"10.0.0.1":        "10.0.0.1",
		"10.0.0.1:51820":  "10.0.0.1",
		"::1":             "::1",
		"example.com":     "example.com",
		"example.com:443": "example.com",
	}
	for input, want := range cases {
		if got := hostOf(input); got != want {
			t.Errorf("hostOf(%q) = %q，想要 %q", input, got, want)
		}
	}
}
