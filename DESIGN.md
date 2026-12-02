# DESIGN.md

Scope Status 的设计：服务与网站状态看板。单文件静态二进制，容器里跑，数据目录即全部状态。

## 1. 部署

| 环境变量                 | 默认值                 | 说明                                                     |
| ------------------------ | ---------------------- | -------------------------------------------------------- |
| `DATA_DIR`               | `/data`                | 数据目录：配置 `source.yaml` 与公告 `messages/` 都在这里；必须已经存在且可读写 |
| `TZ`                     | `Asia/Shanghai`        | 时区；影响日志时间戳与公告文件名                         |
| `HOST`                   | `127.0.0.1`            | 监听地址                                                 |
| `PORT`                   | `8080`                 | 监听端口                                                 |
| `AUTH_TOKEN`             | 无                     | **必填**，登录口令；16–128 位大小写字母/数字/下划线，为空或形状不对拒绝启动。读完立刻 Argon2id 散列，进程里只留摘要 |
| `SESSION_SIGNING_KEY`    | 无                     | **必填**，会话 token 的 HMAC 密钥，32–128 位大小写字母/数字/下划线；换它 = 所有会话立刻失效 |
| `READYZ_TOKEN`           | 空                         | 非空时 `/readyz` 必须带 `?token=`；16–128 位大小写字母/数字/下划线，写错拒绝启动 |
| `TRUSTED_PROXIES`        | `127.0.0.1/32,::1/128` | 可信反代来源，决定真实客户端 IP 怎么取                   |
| `STREAM_INTERVAL`        | `5`                    | 服务端定时探测间隔秒数；`0` 表示不起循环（只按需探测）   |
| `MAX_AUTH_CONCURRENCY`   | `32`                   | `/api/auth` 并发闸门：登录被打满不牵连业务                |
| `MAX_API_CONCURRENCY`    | `128`                  | 业务 `/api/*`（不含 `/api/auth`）并发闸门                 |
| `MAX_STATIC_CONCURRENCY` | `64`                   | 静态文件并发上限                                         |
| `GOMEMLIMIT`             | `128MiB`               | Go GC 阈值，由运行时自己读                               |
| `MAX_UPLOAD_BYTES`       | `1073741824`           | 单个附件上限（1 GiB）                                    |

- 并发闸门四道各自独立：静态产物 `MAX_STATIC_CONCURRENCY`、`/api/auth` `MAX_AUTH_CONCURRENCY`、
  业务 `/api/*`（不含 `/api/auth`）`MAX_API_CONCURRENCY`、`/readyz` 固定 4；`/livez` 不设闸——
  「活着就答得上」是它的语义，而任何闸门都可能被洪泛占满。闸门满了就排队等，客户端先放弃就回 `503`。

- 配置与状态同目录，配置路径写死为 `<DATA_DIR>/source.yaml`：容器把配置当 ConfigMap 挂在数据目录里，
  状态挂 PVC；挂一个卷就是应用的全部。
- 三个密钥（`AUTH_TOKEN` / `SESSION_SIGNING_KEY` / `READYZ_TOKEN`）走 `k8s.scope-status.yaml` 里的 `Secret`
  （`envFrom.secretRef`），清单里只是占位值，部署前必须换掉；`ConfigMap` 只放非敏感项。
- 启动即失败：`AUTH_TOKEN` / `SESSION_SIGNING_KEY` 没设或形状不合规 / 配置文件不存在 / 解析不通过 / 数据目录不存在或不可写，进程直接报错退出，不做任何降级。
- 配置路径没有第二个来源，也没有环境变量能改它；改 `DATA_DIR` 就等于改配置路径，界面上与 `/api/stats` 里显示的永远是当前生效的那一份。
- Kube 部署时 `<DATA_DIR>/source.yaml` 由人手动放进卷（`podman cp` 或宿主目录型 PV），清单里不挂它。
- 工具链版本在 `go.mod`、`Dockerfile`、CI、`frontend/package.json` 四处对齐（当前 go 1.27.4 / node 26.14.0 / pnpm 12.25.1）。

## 2. 页面

两个入口：主站 `/` 与认证页 `/auth`。主站分左右两栏——左栏星图，右栏网站与公告；
顶栏常驻：标题、在线概况、轮询状态、刷新、重载配置、语言、主题。

| 区域 | 内容                                                                 |
| ---- | -------------------------------------------------------------------- |
| 星图 | 服务均匀分布在核心节点周围的椭圆轨道上（超过 6 个轨道放大）；在线亮、离线暗；悬停或点按浮出详情卡：地址、协议、延迟、探测明细、`fast_copy` 一键复制 |
| 网站 | 站点图标 + 名称可点开；显示 HTTP 状态与延迟                          |
| 公告 | 标题 + 两行正文摘要 + 相对时间，按活动时间倒序；「新建」开弹窗，点卡片改，删除要点两次（先变「确认删除」） |

- ≤820px：星图收起为服务列表（名称、地址、状态、延迟），右栏改为上下堆叠，页面不再锁视口高度。
- 进站先查会话：本地有会话就直接进主站（失效了主站会 401 把人送回 `/auth`），没有就去 `/auth`。
  认证页把原始 `AUTH_TOKEN` 交给 `POST /api/auth`，换回一条会话 token 存进 `localStorage`，再回首页；
  原始 token 不留浏览器。认证步骤至少 1 秒加一段随机抖动，这期间按钮是「校验中…」。
  会话是**无状态签名 token**（30 天有效期），服务端不存会话，所以重启不影响已登录的浏览器，过期后再登录一次。
  主站与认证页共用一套主题与语言设置。
- 主题：默认浅色，可切深色，记在 `localStorage`。
- 语言：默认按 `navigator.language`（`zh*` → 简体中文，其余 → English），顶栏可切换，记在
  `localStorage`；每次 `fetch` 带 `Accept-Language`，服务端错误文案跟着一起切。

## 3. 接口

除附件下载外一律 `application/json`；错误体统一是 `{"code": "…", "detail": "…"}`：`code` 是由文案键推出的
稳定大写下划线标识（如 `MESSAGES_ERROR_TITLE_REQUIRED`），`detail` 是按 `Accept-Language` 渲染好的文案；
前端只展示 `detail`，`code` 供脚本与日志判断。`/api/*` 下的 404 / 405 也是这个形状，
405 带 `Allow`（`GET` 按 Go 的语义写成 `GET, HEAD`）。

**鉴权**：除 `POST /api/auth` 外，所有 `/api/*` 都要 `Authorization: Bearer <会话 token>`；
原始 `AUTH_TOKEN` 只在登录那一次上路，不能当会话用。没带、格式不对、会话不对都是 `401` +
`WWW-Authenticate: Bearer`，`detail` 按语言渲染。静态资源（含 `/auth` 页）与 `/livez` `/readyz` 不受影响：
浏览器要能先打开认证页，kubelet 要能直接探。

`POST /api/auth` 是**认证步骤**：原始 token 走 Argon2id 摘要校验，成功与失败都至少花 1 秒（再加 0–200 ms 抖动），
别让人拿它当高速试探口；通过了才签一条会话 token 回去。会话格式：

```
<base64url(exp|nonce)>.<base64url(HMAC-SHA256(SESSION_SIGNING_KEY, "v1|" + 前面那段))>
```

服务端**不存任何会话**：验签就是拿收到的原文重算一遍 MAC（微秒级），再看 `exp` 有没有过；
所以除登录外的每个请求都不跑 Argon2id。签的是 token 里那段原文、不是解码后的字段，不存在「解析再拼回去」的歧义；
`v1|` 是版本域，换格式就换它，老 token 自然全部失效。
带上 `&` 的 `exp=…&nonce=…&sign=…` 写法没有采用：RFC 6750 的 `b64token` 不允许 `&`，严格的网关会直接判为非法凭证。

响应头默认带 `Content-Language` + `Vary: Accept-Language`，以及 `X-Content-Type-Options: nosniff`、
`Referrer-Policy: no-referrer`、`X-Frame-Options: DENY`，还有一条整站 CSP：`script-src 'self'`（页面里没有内联脚本，
防闪主题是同源的 `/theme.js`）、`style-src 'self' 'unsafe-inline'`（Vue 的 `:style` 落在 style 属性上）、
`img-src 'self' https:`（站点图标来自被监控站点自己的 URL）、`connect-src 'self'`、`frame-ancestors 'none'`、
`base-uri 'none'`、`form-action 'self'`、`object-src 'none'`。
故意不带 `upgrade-insecure-requests`：它会把明文页面上的子资源改写成 https，而本站常用明文内网地址访问，
实测那样的页面下 CSS / JS 全被升级成 https 而白屏；TLS 与 HSTS 都归反代。

| 方法         | 路径                                    | 说明                                                         |
| ------------ | --------------------------------------- | ------------------------------------------------------------ |
| `POST`       | `/api/auth`                             | 原始 token 换一条会话：`{ok:true, token}`；至少 1 秒 + 抖动，不对 `401`（唯一免鉴权的 /api 口） |
| `GET`        | `/api/status`                           | 当前共享快照；还没有快照时 `204`                             |
| `GET`        | `/api/status?force=1`                   | 强制探一次再回                                               |
| `POST` `GET` | `/api/reload`                           | 重读 `<DATA_DIR>/source.yaml`，成功则立刻探一次              |
| `GET`        | `/api/stats`                           | 运维诊断：进程内部状态与计数（探针不吐这些，别当健康检查用） |
| `GET`        | `/api/messages`                         | 未删除公告列表（标题、正文、附件都是完整内容）；`?since=<Unix 毫秒>` 只要「最近一次活动」晚于该时刻的 |
| `POST`       | `/api/messages`                         | 新建；`201`                                                  |
| `GET`        | `/api/messages/{id}`                    | 看一条                                                       |
| `PATCH`      | `/api/messages/{id}`                    | 改标题 / 正文 / 附件                                         |
| `POST`       | `/api/messages/{id}/delete`             | 打删除标志位并回收无人引用的附件                             |
| `PUT`        | `/api/messages/files?name=<文件名>`     | 附件上传：请求体就是裸文件流，不拼 multipart                 |
| `GET`        | `/api/messages/files/{sha256}?id=`      | 下载附件；附件池共享，必须指明是哪个消息引用的它             |
| `GET`        | `/livez`                                | 进程活着就 `200`，不记日志                                   |
| `GET`        | `/readyz?token=`                        | 依赖就绪（配置已载入、数据目录可写）才 `200`，记一条审计日志 |
| `GET`        | `/`、`/auth` 及其余路径                 | 内嵌前端产物；`/auth` 映射到 `auth.html`；未知 `/api/*` 回 `404` JSON |

`POST /api/reload` 成功时回 `{ok, message, services, links, reloadCount, sourcePath, snapshot}`：
`message` 是服务端按 `Accept-Language` 渲染好的一句提示，`snapshot` 就是下面那份快照（`reused: false`）。
失败时回 `500`，`detail` 就是配置校验的报错原文，旧配置继续生效。

服务端渲染的文案（探测 `detail`、错误正文）按**请求**的 `Accept-Language` 决定；
前端的界面文案走自己的表，切语言立即生效，服务端渲染的那部分要等下一次请求才换语言。

### 3.1. 快照

```json
{
  "title": "Scope Status",
  "generatedAt": "2026-10-12T23:35:03+08:00",
  "durationMs": 412.5,
  "reloadable": true,
  "reloadCount": 0,
  "streamInterval": 5,
  "services": [
    {
      "name": "MC 服务器", "host": "10.0.0.9", "port": 25565, "address": "10.0.0.9:25565",
      "protocol": "a2s", "fastCopy": "mc 10.0.0.9", "category": "server",
      "properties": {}, "online": true, "latencyMs": 8.1,
      "detail": "A2S_INFO 有回应", "method": "a2s", "status": "up"
    }
  ],
  "servicesGroups": [
    {
      "id": "server", "label": "服务器", "order": 20, "total": 1, "online": 1,
      "services": [
        {
          "name": "MC 服务器", "host": "10.0.0.9", "port": 25565, "address": "10.0.0.9:25565",
          "protocol": "a2s", "fastCopy": "mc 10.0.0.9", "category": "server",
          "properties": {}, "online": true, "latencyMs": 8.1,
          "detail": "A2S_INFO 有回应", "method": "a2s", "status": "up"
        }
      ]
    }
  ],
  "servicesSummary": { "total": 1, "online": 1, "offline": 0 },
  "links": [
    {
      "name": "面板", "url": "https://panel.example.com/", "probeUrl": "https://panel.example.com/",
      "expectStatus": 200, "properties": {}, "online": true, "latencyMs": 88.2,
      "detail": "HTTP 200", "status": "up", "faviconUrl": "https://panel.example.com/favicon.ico"
    }
  ],
  "linksSummary": { "total": 1, "online": 1, "offline": 0 }
}
```

- `services` 是扁平的全量列表，`servicesGroups` 是按 `category` 分好组的同一批对象。
- `streamInterval` 是服务端定时探测间隔秒数（即 `STREAM_INTERVAL`）；`reused` 为 `true` 表示直接复用上一轮结果。
- 网站图标（`faviconUrl`）**异步**抓：`For` 只读缓存，未命中就丢给后台（同 origin 只抓一次），
  所以某一帧里它可能是 `null`，下一帧补上——抓图标最慢要十几秒，不能挂在探测的关键路径上。
- `status` 只有 `up` / `down`；判不出结论（域名解析不了）时整个探测报错，
  不编状态：`/api/status?force=1` 会回 `500`（`detail` 是原因），定时循环记一条带文案键的日志后继续下一轮。

### 3.2. 轮询

- 前端每 5 秒并发 `GET /api/status` 与 `GET /api/messages`，每次取整份快照与整份列表，不做增量。
- 页面切到后台（`document.hidden`）时跳过该轮，回到前台立刻补一次。
- 公告新建 / 编辑成功后立即刷新一次，不等下一个周期。
- 请求失败时顶栏状态灯变灰，下一轮成功后恢复；已显示的数据不清空，也不弹错误。

## 4. 存储

### 4.1. `<DATA_DIR>/source.yaml`

这份文件是本机手写的，里面通常有密码，所以整个数据目录都不入库；入库的只有 `source.example.yaml` 这份示例。
路径固定成 `DATA_DIR` 根下的 `source.yaml`，没有配置项能改它。

顶层 mapping，两块：`services` / `links`（`probe`、`title` 可选）。字符串字段一律要求非空，类型不对就报错，
不猜、不转换；字段名只有表里这一种写法，不认别名。
分组不用声明：`services` 用 `category`（没写就是内置「服务」）。

| 字段            | 适用             | 约束                                                                       |
| --------------- | ---------------- | -------------------------------------------------------------------------- |
| `name`          | services / links | 非空字符串，同一页内不要求唯一                                             |
| `properties`    | services / links | 名称 → 值的映射，按书写顺序展示；值可以是数字、布尔                        |
| `category`      | services         | 分组名（转小写、空格转 `-`）；不写就进内置「服务」组                       |
| `host` `port`   | services         | `host` 非空；`port` 1–65535                                                |
| `protocol`      | services         | `tcp` / `a2s` / `q3` / `udp`（`udp` 必须配 `payload`，十六进制）             |
| `fast_copy`     | services         | 可复制的内容（连接命令、地址等）                                                           |
| `url`           | links            | `http(s)://` 开头的完整地址                                                |
| `probe_url`     | links            | 探测地址；不写就探 `url`                                                   |
| `expect_status` | links            | 视为「通」的 HTTP 状态码，默认 `200`                                       |
| `probe`         | 顶层             | `timeout`（秒）、`concurrency`                                              |

探测方式由条目自己决定：服务看 `protocol`，网站固定走 HTTP。

### 4.2. `DATA_DIR/messages`

盘上只有两样东西，不分公告类型：

- `messages/message-yyyy-MM-dd-HH-mm-ss-ms(4)-随机6位.json` —— 一条公告一个文件。
  创建时间只在文件名里（唯一真相来源），消息本体按原样存：

  ```json
  {
    "title": "标题",
    "text": "正文",
    "updatedAt": 1760273703085,
    "attachments": [{ "sha256": "<64 hex>", "name": "豆包.png", "size": 3872014 }],
    "isDeleted": false
  }
  ```

  标题必填，正文与附件可空；`updatedAt` 只在改过之后出现。公告不分类型，盘上没有 `kind` / 口令字段。
  读到不合规的文件（缺 `title` / `isDeleted`、类型不对、id 对不上文件名）就是 `500`，
  不修复、不跳过；不认识的字段忽略。

- `messages/files/<sha256>` —— 附件池，按内容寻址，同内容天然一份。上传时边写边算 sha256，
  写完按内容改名；池子里已有就丢掉刚写的临时文件。

删除用 `isDeleted` 标志位：json 原地保留，随后扫一遍所有 `message*.json`，只回收不再被任何
**未删除**消息引用的池内文件。回收只由删除触发，孤儿附件（传了又没发）等下一次删除才会被扫掉。

## 5. 安全模型

- **一道门：`AUTH_TOKEN`**。除 `POST /api/auth` 外的每个 `/api/*` 请求都要
  `Authorization: Bearer <token>`。空值拒绝启动，不提供默认值——没设就等于把接口敞开。
- **内存里只有原始 token 的摘要**：启动时读进来的 token 立刻过 Argon2id（`m=19 MiB, t=2, p=1`，盐随机，PHC 串），
  明文那份随 `loadEnv` 返回一起不可达，`api.Options` 里只有摘要。三个密钥（`AUTH_TOKEN` / `SESSION_SIGNING_KEY` /
  `READYZ_TOKEN`）读完一律 `os.Unsetenv`：进程自己的环境表里不再有它们。每个请求把请求头里那份 token
  用同一个盐再散一遍，`crypto/subtle` 恒定时间比较（一次约 30 ms、19 MiB，同并发最多 4 个哈希在算）。
  `os.Unsetenv` 只挡住子进程继承，挡不住同 uid 进程读 `/proc/<pid>/environ` 里的原始 exec 环境块；
  真要躲开这一层，只能让密钥不进环境变量（Secret 挂成文件 + `*_FILE` 读一次）。
- **认证步骤至少 1 秒**：`POST /api/auth` 无论成功失败都补足到 `1s + 0–200 ms` 的随机等待
  （`api.DefaultAuthFloor` / `authFloorJitter`，用例里可注入更短的下限），快慢里读不出原始 token 对不对。
- **原始 token 只走一次**：登录验过后换成会话 token 回去，之后每个请求带的都是会话。
- **会话是无状态签名 token**：服务端只留一把 HMAC 密钥（`SESSION_SIGNING_KEY`，部署级，
  多副本共用同一把就互通）。代价与规矩：
  - 有效期 TTL 是**唯一**的下线方式（`sessionTTL = 30 天`，在 `main.go`），没有逐条吊销、也没有登出接口；
  - 服务端重启**不再**让会话失效（这正是无状态的收益）；
  - 换 `SESSION_SIGNING_KEY` 是"全员登出"开关；而只换 `AUTH_TOKEN` **不会**踢掉已有会话，两者要一起换；
  - 签名密钥必须保持可用，所以不能像 `AUTH_TOKEN` 那样只留摘要，只能存在进程内存里（读完清环境变量）。
- 服务端每个请求的审计日志只记 `client_ip` 与结果，token 一个字符都不进日志。
- **界面是公开的**：`index.html` / `auth.html` / 静态资源不含数据，谁都拿得到；数据全在 `/api/*` 后面。
  浏览器进站先看 `localStorage` 里有没有 token，没有就去 `/auth`；任何 API 回 `401` 就清掉本地 token 并回认证页。
- token 就存在 `localStorage` 里：页面用 Vue 的插值渲染消息，没有任何用户内容进 `innerHTML`，
  不存在把 token 读走的注入点。
- 未读只有浏览器一侧知道：读到哪儿的记号（`scope-status-messages-read`，值是消息「最近一次活动」的 Unix 毫秒）
  存 `localStorage`，服务端不存任何人的读状态；未读数就是拿这个记号问 `GET /api/messages?since=` 得到的
  `summary.total`。人正看着消息那屏就算已读，切走时再问一次。
- 公告的标题、正文与附件对所有进站的人可见、可改、可删；盘上是明文，没有第二种可见性。
- 应用不做 TLS / 限流，交给反代；应用只做输入上限与校验（体积、字段长度、类型）。
- 附件名只取最后一段并去掉控制字符，不当路径用。
- 数据目录 `0700`、公告文件与附件 `0600`，启动时收紧，`/readyz` 持续断言。
- `/livez` 永远 `200` 且不记日志；`/readyz` 口令不对回 `401`（带 `WWW-Authenticate: Bearer`）、
  依赖没就绪回 `503`，失败细节只进后端日志。

## 6. i18n

- 键是点号分层的符号名，中英各一张表，前后端各一份：后端 `i18n/zh-cn.lang`、`i18n/en-us.lang`，
  前端 `frontend/i18n/zh-cn.lang`、`en-us.lang`；均为 JSON，分别由 `go:embed` 与 Vite `?raw` 内嵌。
- 后端只负责「键 + 参数」的渲染（`Accept-Language` 按 `zh` / `en` 前缀协商），业务层不拼文案；
  前端负责界面文案与 `{name}` 占位符。`Content-Language` 回 `zh-cn` / `en-us`。
- 未知键原样返回键名，没有回退：漏配在界面上一眼可见。
