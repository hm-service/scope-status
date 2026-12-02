// Package i18n 是后端文案表：业务层只给「键 + 参数」，渲染成哪种语言由 HTTP 层决定。
//
// 未知键原样返回键名，表里缺一条就漏一条，不做回退。
package i18n

import (
	"embed"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

type Lang string

const (
	Zh Lang = "zh-cn"
	En Lang = "en-us"
)

// Default 是请求没带 Accept-Language 时的语言。
const Default = Zh

type Key string

func (k Key) String() string { return string(k) }

// 配置解析。
const (
	KeyConfigMissing               Key = "config.error.missing"
	KeyConfigUnreadable            Key = "config.error.unreadable"
	KeyConfigEmpty                 Key = "config.error.empty"
	KeyConfigNotMapping            Key = "config.error.not-mapping"
	KeyConfigSyntax                Key = "config.error.syntax"
	KeyConfigDuplicateKey          Key = "config.error.duplicate-key"
	KeyConfigTitle                 Key = "config.error.title"
	KeyConfigHostInvalid           Key = "config.error.host-invalid"
	KeyConfigCategoryType          Key = "config.error.category-type"
	KeyConfigPropsNotMapping       Key = "config.error.properties-not-mapping"
	KeyConfigPropEmptyName         Key = "config.error.property-empty-name"
	KeyConfigPropNotScalar         Key = "config.error.property-not-scalar"
	KeyConfigServicesNotList       Key = "config.error.services-not-list"
	KeyConfigServiceNotObject      Key = "config.error.service-not-object"
	KeyConfigServiceName           Key = "config.error.service-name"
	KeyConfigServiceHost           Key = "config.error.service-host"
	KeyConfigServicePort           Key = "config.error.service-port"
	KeyConfigServicePortRange      Key = "config.error.service-port-range"
	KeyConfigServiceProtocol       Key = "config.error.service-protocol"
	KeyConfigServicePayload        Key = "config.error.service-payload"
	KeyConfigServicePayloadMissing Key = "config.error.service-payload-missing"
	KeyConfigServicePayloadUnused  Key = "config.error.service-payload-unused"
	KeyConfigServiceFastCopy       Key = "config.error.service-fast-copy"
	KeyConfigLinksNotList          Key = "config.error.links-not-list"
	KeyConfigLinkNotObject         Key = "config.error.link-not-object"
	KeyConfigLinkName              Key = "config.error.link-name"
	KeyConfigLinkURL               Key = "config.error.link-url"
	KeyConfigLinkURLInvalid        Key = "config.error.link-url-invalid"
	KeyConfigLinkProbeURL          Key = "config.error.link-probe-url"
	KeyConfigLinkExpectStatus      Key = "config.error.link-expect-status"
	KeyConfigLinkExpectStatusRange Key = "config.error.link-expect-status-range"
	KeyConfigProbeNotMapping       Key = "config.error.probe-not-mapping"
	KeyConfigProbeTimeout          Key = "config.error.probe-timeout"
	KeyConfigProbeTimeoutRange     Key = "config.error.probe-timeout-range"
	KeyConfigProbeConcurrency      Key = "config.error.probe-concurrency"
)

// 探测。
const (
	KeyProbeDNS           Key = "probe.error.dns"
	KeyProbeMethod        Key = "probe.error.method"
	KeyProbeProtocol      Key = "probe.error.protocol"
	KeyDetailTCPTimeout   Key = "probe.detail.tcp-timeout"
	KeyDetailTCPFailed    Key = "probe.detail.tcp-failed"
	KeyDetailTCPRefused   Key = "probe.detail.tcp-refused"
	KeyDetailTCPOK        Key = "probe.detail.tcp-ok"
	KeyDetailHTTPStatus   Key = "probe.detail.http-status"
	KeyDetailHTTPTimeout  Key = "probe.detail.http-timeout"
	KeyDetailHTTPFailed   Key = "probe.detail.http-failed"
	KeyDetailUDPNoReply   Key = "probe.detail.udp-no-reply"
	KeyDetailUDPRefused   Key = "probe.detail.udp-refused"
	KeyDetailUDPBytes     Key = "probe.detail.udp-bytes"
	KeyDetailA2SOK        Key = "probe.detail.a2s-ok"
	KeyDetailQ3OK         Key = "probe.detail.q3-ok"
	KeyDetailUDPBadReply  Key = "probe.detail.udp-bad-reply"
	KeyDetailLinkStatus   Key = "probe.detail.link-status"
	KeyDetailLinkMismatch Key = "probe.detail.link-mismatch"
	KeyDetailLinkFailed   Key = "probe.detail.link-failed"
	KeyDetailLinkTimeout  Key = "probe.detail.link-timeout"
)

// 消息。
const (
	KeyMessageBadID          Key = "messages.error.id"
	KeyMessageNotFound       Key = "messages.error.not-found"
	KeyMessageDeleted        Key = "messages.error.deleted"
	KeyMessageNameMissing    Key = "messages.error.name-missing"
	KeyMessageNameInvalid    Key = "messages.error.name-invalid"
	KeyMessageEmpty          Key = "messages.error.empty"
	KeyMessageTitleRequired  Key = "messages.error.title-required"
	KeyMessageAttsNotArray   Key = "messages.error.attachments-not-array"
	KeyMessageSHABad         Key = "messages.error.sha-invalid"
	KeyMessageSHAFormat      Key = "messages.error.sha-format"
	KeyMessageFileNotInPool  Key = "messages.error.file-not-in-pool"
	KeyMessageFileTooBig     Key = "messages.error.file-too-big"
	KeyMessageDeclaredTooBig Key = "messages.error.declared-too-big"
	KeyMessageFileGone       Key = "messages.error.file-gone"
	KeyMessageNotReferenced  Key = "messages.error.not-referenced"
	KeyMessageIDRequired     Key = "messages.error.id-required"
	KeyMessageBodyNotJSON    Key = "messages.error.body-not-json"
	KeyMessageBodyNotObject  Key = "messages.error.body-not-object"
	KeyMessageBrokenFile     Key = "messages.error.broken-file"
	KeyMessageFileNotObject  Key = "messages.error.file-not-object"
	KeyMessageFileFields     Key = "messages.error.file-fields"
	KeyMessageFileAtts       Key = "messages.error.file-attachments"
	KeyMessageFileAttEntry   Key = "messages.error.file-attachment-entry"
	KeyMessageFileUpdatedAt  Key = "messages.error.file-updated-at"
	KeyMessageBodyTooBig     Key = "messages.error.body-too-big"
	KeyMessageBodyType       Key = "messages.error.body-type"
	KeyMessageSinceInvalid   Key = "messages.error.since-invalid"
)

// HTTP 层。
const (
	KeyAppTitle             Key = "app.title"
	KeyHTTPNotFound         Key = "http.error.not-found"
	KeyHTTPNotReady         Key = "http.error.not-ready"
	KeyHTTPNotReadyCause    Key = "http.error.not-ready-cause"
	KeyHTTPTokenBad         Key = "http.error.token-bad"
	KeyHTTPAuthRequired     Key = "http.error.auth-required"
	KeyHTTPInternal         Key = "http.error.internal"
	KeyHTTPNoFlush          Key = "http.error.no-flush"
	KeyHTTPBusy             Key = "http.error.busy"
	KeyHTTPMethodNotAllowed Key = "http.error.method-not-allowed"
	KeyReloadOK             Key = "reload.message"
	KeyCategoryOther        Key = "category.other"
)

// 内置分类名。用户在 source.yaml 里写了 label 就用用户的，没写才落到这里。
const (
	KeyCategoryFriend  Key = "category.friend"
	KeyCategoryService Key = "category.service"
	KeyCategoryServer  Key = "category.server"
	KeyCategoryCloud   Key = "category.cloud"
	KeyCategoryNAS     Key = "category.nas"
	KeyCategoryRouter  Key = "category.router"
	KeyCategoryIoT     Key = "category.iot"
	KeyCategoryWork    Key = "category.work"
)

//go:embed zh-cn.lang en-us.lang
var langFS embed.FS

var tables = map[Lang]map[Key]string{}

func init() {
	for lang, name := range map[Lang]string{Zh: "zh-cn.lang", En: "en-us.lang"} {
		data, err := langFS.ReadFile(name)
		if err != nil {
			panic(fmt.Sprintf("i18n: read %s: %v", name, err))
		}
		raw := make(map[string]string)
		if err := json.Unmarshal(data, &raw); err != nil {
			panic(fmt.Sprintf("i18n: parse %s: %v", name, err))
		}
		table := make(map[Key]string, len(raw))
		for key, text := range raw {
			table[Key(key)] = text
		}
		tables[lang] = table
	}
}

// T 渲染一条文案；语言或键不认识时原样返回键名。
func T(lang Lang, key Key, args ...any) string {
	text, ok := tables[lang][key]
	if !ok {
		return string(key)
	}
	if len(args) == 0 {
		return text
	}
	return fmt.Sprintf(text, args...)
}

// Negotiate 从 Accept-Language 里挑一个支持的语言：按 q 值取最高的 zh / en。
func Negotiate(header string) Lang {
	best, bestQ := Default, -1.0
	for _, part := range strings.Split(header, ",") {
		fields := strings.Split(part, ";")
		tag := strings.ToLower(strings.TrimSpace(fields[0]))
		if tag == "" {
			continue
		}
		q := 1.0
		for _, field := range fields[1:] {
			name, value, found := strings.Cut(strings.TrimSpace(field), "=")
			if !found || strings.TrimSpace(name) != "q" {
				continue
			}
			parsed, err := strconv.ParseFloat(strings.TrimSpace(value), 64)
			if err != nil {
				continue
			}
			q = parsed
		}
		var lang Lang
		switch {
		case tag == "*":
			lang = Default
		case strings.HasPrefix(tag, "zh"):
			lang = Zh
		case strings.HasPrefix(tag, "en"):
			lang = En
		default:
			continue
		}
		if q > bestQ {
			best, bestQ = lang, q
		}
	}
	return best
}
