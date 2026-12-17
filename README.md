# PxPal 收藏 · Windows 本地游戏盘管理（v1.0.0）

一个 **单文件 Windows 小程序**：双击即可运行，无需安装 Node / Go / Python 等任何运行环境。
界面在程序自己的窗口（内嵌 WebView2）中打开，支持导入 / 导出游戏盘数据，并可与 PxPal **双向同步**（拉取 / 推送，均先预览再写入）。

- **版本**：1.0.0 正式版
- **程序**：`PxPalCollection.exe`（约 12MB，Windows 10/11 x64）
- **默认数据**：首次启动为空收藏（0 条），不内置任何历史收藏记录；可通过「从 PxPal 同步」拉取，或导入 JSON / 手动添加
- **封面库**：**发布版 exe 内置 105 张** PxPal 风格封面（去重后的 case-front 图，离线可显示）；**源码仓库不含封面图片**（`covers/` 只保留说明文件）
- **程序包内容**：仅 `PxPalCollection.exe` 与 `README.md`，不附带界面预览图片
- **界面布局**：参照 PxPal 的「左侧导航 + 右侧玻璃主面板」；窄窗口侧栏变为抽屉，网格变为 4 列

## 快速开始

1. 把 `PxPalCollection.exe` 放到任意一个可写的文件夹（例如 D 盘新建一个目录）。
2. **双击 `PxPalCollection.exe`**：直接弹出程序自己的窗口（标题「PxPal 收藏」，内嵌 WebView2，**不是浏览器标签页**，没有地址栏），里面就是收藏界面。
3. 退出程序：**关闭这个程序窗口**（右上角 ×）即可；也可以在任务管理器结束 `PxPalCollection.exe`。界面内不提供退出按钮。
   再次双击 exe 会再开一个窗口指向同一份本地数据（不会重复启动后台服务）。

补充：

- 程序窗口使用 Windows 自带的 **Microsoft Edge WebView2 运行时**（Windows 10/11 一般已预装）。
  如果系统缺少该运行时，程序会弹出提示并**自动改用系统默认浏览器**打开页面；也可安装
  [WebView2 Runtime](https://developer.microsoft.com/microsoft-edge/webview2/) 后恢复窗口模式。
- 想始终用系统浏览器打开：运行时加 `--browser` 参数（例如在 cmd 里执行 `PxPalCollection.exe --browser`）。
  此时无控制台窗口（GUI 程序），退出请在任务管理器结束 `PxPalCollection.exe`。
- 如果之前运行过旧版本，请先在任务管理器结束旧的 `PxPalCollection.exe` 再运行本版本。

首次运行会在 exe 同目录自动生成 `pxpal-data.json`（保存收藏数据），**初始为 0 条**。
如果 exe 所在目录不可写（例如放在 `C:\Program Files` 下），数据会自动改存到
`%AppData%\PxPalCollection\pxpal-data.json`。

> **第一次打开看到空列表是正常的**：空列表里有「从 PxPal 同步」主按钮与「添加游戏盘」。
> 点「从 PxPal 同步」→ 填 PxPal 地址与登录 PIN → 预览确认后即可把 PxPal 里的收藏拉到本地。
> 添加新盘时点「添加游戏盘」，先搜索游戏库并选择带封面的游戏，再填写盘的信息。导入 JSON 可从侧栏底部工具区进入。

> 程序未做代码签名，Windows 首次运行可能出现 SmartScreen 提示：点「更多信息 → 仍要运行」即可。

## 功能

| 功能 | 说明 |
| --- | --- |
| 整体布局 | 参照 PxPal：左侧 **264px 玻璃侧栏**（PSN 用户头像 + 欢迎区、收藏状态导航、2 列平台磁贴、工具按钮、本地数据状态），右侧 **玻璃主面板**（顶部工具栏：侧栏开关 / 搜索 / 网格·列表切换 / 排序 / 圆形添加按钮；下方「实体收藏」标题与「显示 X / Y 张 · 平台数 / 总成本」汇总，再下方封面网格）。窗口宽度 ≤900px 时侧栏收起为左侧抽屉，主面板占满窗口 |
| 收藏浏览 | PxPal 风格封面（自带平台横幅；发布版 exe 内置 105 张，离线可显示；源码仓库不含封面图，自行编译且未放入封面时会回退到 `gameIconUrl` / 首字母封面）；网格/列表均为透明卡片条目，**所有平台封面盒子等高对齐**（142:191 比例，PS5 等宽封面更宽、Switch 等窄封面更窄，高度一致），水平居中；桌面 1440px 下 7 列、卡片宽约 143px；网格下方显示「游戏名 / 平台 · 地区 / 在架·已售出·已外借」；列表行额外显示「版本 · 完整度 · 购入日期」与状态、成本 |
| 搜索 / 筛选 / 排序 | 顶部工具栏搜索（游戏名、平台、游戏 ID）；侧栏「全部实体盘 / 在架 / 已售出 / 已外借」状态筛选；平台磁贴筛选（再次点击取消）；名称 / 价格排序 |
| 游戏盘详情 | PxPal 风格**右侧检查器面板**（376px，点击卡片滑出，收藏网格同时缩窄；窄屏为全屏面板）：顶部返回 / 详情 / 编辑 / 更多（删除）；内容为居中封面、居中标题、版本·平台·地区·状态 chips、三格统计卡（总成本 / 成色 / 完整度），以及单列圆角卡片分组「购入信息 / 成色（三列成色条）/ 外借信息 / 售出信息 / 外置特典 / 存放位置 / 收藏备注 / 获取备注」（有内容才显示对应分组） |
| 添加 / 编辑 / 删除 | **点「添加游戏盘」先搜索游戏库并选中带封面的游戏，再进入添加表单**；搜索默认**直连 IGDB**，也可切换「通过 PxPal」；选中后自动带入游戏名称、游戏 ID、封面、可选平台。表单字段参照 PxPal：自定义名称、平台、版本、地区、所有权、获取状态、完整度、光盘/外盒/说明书成色、获取方式/来源、购入日期、购入价格（原币 + 币种 + 本币价格）、附加费用、存放位置备注、外置特典多选、外借信息、售出信息、收藏备注、获取备注；含条件校验（外币需本币价格、外借需填借给谁、金额需为数字等）。保留「不搜索，手动填写」作为兜底入口 |
| 空状态引导 | 首次打开（0 条）时显示「从 PxPal 同步」主按钮与「添加游戏盘」；筛选无结果时只显示「清除筛选」 |
| 统计 | 侧栏实时显示全部 / 在架 / 已售出 / 已外借数量与各平台数量；主区副标题显示当前显示数 / 总数 / 平台数，并显示购入总成本 |
| 导出 JSON | 完整字段收藏数据（format `pxpal-records` v2，含新增必需 5 字段与全部字段），可再次导入，也可用于向 PxPal 新增 |
| 导出 CSV | 中文表头 + UTF-8 BOM，Excel 直接打开查看（**CSV 仅导出，不支持导入**） |
| 导入 JSON | 先预览条数与记录名，确认后整体覆盖；覆盖前自动备份原数据；旧版 5 字段导出文件仍可导入，缺失字段按 PxPal 网页默认值补齐 |
| 自动备份 | 每次导入 / 从 PxPal 拉取写回前备份到同目录 `backups\pre-import-*.json`，最多保留 20 份 |
| **与 PxPal 双向同步（增量）** | 连接 PxPal（地址 + PIN）后选择方向，**两个方向都先预览增量、确认后才写入**：<br>· **从 PxPal 同步到本软件**：拉取 PxPal 新增记录，并用 PxPal 数据更新本地匹配记录；本地独有记录保留不删除；写入前自动备份<br>· **从本软件同步到 PxPal**：把本地有、PxPal 没有的记录逐条新增写入（带入完整字段）；只新增，不修改、不删除原站数据 |
| 界面 | 浅色 / 深色主题、PxPal 风格玻璃面板与冷色渐变背景、侧栏可折叠、窄窗口抽屉 + 4 列网格、Toast 提示 |
| 本地服务 | 只监听 `127.0.0.1`，数据保存在本机；页面在程序自己的窗口（内嵌 WebView2）中打开 |
| 程序窗口 | 内嵌 WebView2 的原生窗口，带自定义图标与标题「PxPal 收藏」；**自动记住上次调整后的窗口大小**（保存于数据目录的 `pxpal-config.json`，下次启动按该大小居中打开；最小化/最大化不覆盖普通大小）；关闭窗口即退出；缺少 WebView2 运行时自动回退到系统浏览器 |
| 程序图标 / 头像 | 自定义应用图标（多尺寸 16/32/48/64/128/256 ico，透明圆角）：exe 文件图标、程序窗口图标与页面 favicon 统一；侧栏顶部在连接 PxPal 后显示从 PxPal `/api/avatar` 同步的 **PSN 用户头像**（缓存为 `avatar.png`），尚未同步时用应用图标兜底 |

## 导入 / 导出格式

导出 JSON 包含**完整字段**（format `pxpal-records`，version 2）：

```json
{
  "title": "PxPal 实体盘收藏数据",
  "description": "...",
  "format": "pxpal-records",
  "version": 2,
  "exportedAt": "2026-12-17T13:00:00Z",
  "count": 106,
  "requiredFields": ["gameId", "gameName", "gameIconUrl", "platform", "purchasePrice"],
  "records": [
    {
      "gameId": "403174",
      "gameName": "Dragon Quest Monsters: The Withered World",
      "gameIconUrl": "https://images.igdb.com/igdb/image/upload/t_cover_big_2x/coctri.jpg",
      "platform": "PS5",
      "gameEdition": "STANDARD",
      "ownershipType": "OWNED",
      "acquisitionState": "USED",
      "completeness": "CIB",
      "region": "HONG_KONG",
      "discCondition": "MINT",
      "boxCondition": "MINT",
      "manualCondition": "NA",
      "acquisitionMethod": "PURCHASE",
      "acquisitionDate": "2026-12-17T12:56:27Z",
      "priceCurrency": "CNY",
      "purchasePrice": "230",
      "localizedPrice": "230",
      "additionalCosts": "0",
      "isSold": false,
      "isLentOut": false,
      "bonusItems": []
    }
  ]
}
```

完整记录还可能包含：`customName`、`acquisitionSource`、`isSold/soldDate/soldPrice/soldSelectedCurrency/soldLocalizedPrice/soldTo/soldNotes`、`isLentOut/lentToName/lentDate`、`bonusNotes`、`collectorNotes`、`acquisitionNotes`、`locationNotes`（空值省略）。
必需字段仍是 5 个：`gameId`、`gameName`、`gameIconUrl`、`platform`、`purchasePrice`；字段的取值/中文标签沿用 PxPal meta（版本、地区、成色、所有权、获取状态、完整度、获取方式、外置特典均带完整可选项）。

导入时接受：

1. 本软件导出的完整 JSON（`records` 数组）
2. 旧版 5 字段导出（如 `pxpal-discs-add-required.json`）：缺少的字段按 PxPal 网页默认值补齐
3. 纯记录数组 `[ {...}, {...} ]`
4. PxPal 原始 `/api/disks` 返回的数组（含 `disks` 的对象也行；计算字段会被忽略，其余字段自动提取）

校验规则：`gameName`、`platform`、`purchasePrice` 必填，`purchasePrice` 必须为数字；`gameId`、`gameIconUrl` 可空。导入会**整体覆盖**当前收藏，不是合并。

## 与 PxPal 同步（双向，先预览后写入）

顶部 **「同步」** 按钮打开同步弹窗。首次需要填写 PxPal 地址（不提供默认地址）和登录 PIN（与你部署的 PxPal 登录 PIN 一致），点「连接 PxPal」后选择同步方向。**两个方向都会先显示增量预览，确认后才会写入。**

### 地址、PIN 与自动连接规则

- **PxPal 地址**：首次自己填写；登录成功后保存到 `pxpal-config.json` 的 `pxpal.baseUrl`，之后同步弹窗和 PxPal 搜索弹窗自动回填。不再使用浏览器 localStorage，也没有默认地址。
- **PIN**：不写入磁盘、不写入 localStorage，**重启后为空**。同一次运行中登录成功后只保留在内存里；再次打开同步弹窗时会自动连接并直接进入同步中心；在添加游戏盘的搜索弹窗中，只要 IGDB 凭据为空且已记住 PIN，打开弹窗会直接默认选中「通过 PxPal」并自动连接，不需要再点标签或连接按钮。
- 如果填写 / 记住了 IGDB 凭据，则优先直连 IGDB，不自动连接 PxPal（手动点「连接 PxPal 并搜索」仍可用）。
- 遇到 PIN 错误 / 登录失效等认证错误时会自动清除内存中记住的 PIN，下次需要重新输入；网络错误不会误清。
- **PSN 头像**：连接 PxPal 成功后，本地服务会请求 PxPal 的 `/api/avatar`，缓存到数据目录的 `avatar.png` 并刷新侧栏头像；失败不影响同步。

### 1. 从 PxPal 同步到本软件（拉取）

1. 点「从 PxPal 同步到本软件」，先读取 PxPal 现有记录并与本地比对：
   - 统计：本地记录数 / PxPal 现有数 / **将新增到本软件**数
   - 说明：将更新本地多少条、本地独有（保留不删除）多少条
   - 清单：将要新增（绿标「新增」）或更新（蓝标「更新」）的记录，带封面、名称、平台、游戏 ID、价格
2. 确认无误后点「确认拉取（新增 N / 更新 M）」，程序会：
   - 把 PxPal 新增的记录追加到本地；
   - 对本地能匹配到的记录，用 PxPal 字段覆盖更新（保留本地内部 id）；
   - **本地独有的记录原样保留，不会删除**；
   - 写入前自动把当前本地数据备份到 `backups/pre-import-*.json`。
3. 没有差异时会提示「本地已经与 PxPal 一致」。预览结果 15 分钟内有效，过期需重新预览。
4. 拉取只读 PxPal，不会修改原站数据。

### 2. 从本软件同步到 PxPal（推送）

1. 点「从本软件同步到 PxPal」，预览「本地有、PxPal 没有」的增量：
   - 统计：本地记录数 / PxPal 现有数 / **本次将新增**数
   - 已存在（跳过）条数、PxPal 上多出（本软件没有、不处理）条数
   - 待新增记录清单（封面、名称、平台、价格）
2. 确认后点「确认新增（N 条）」，程序逐条调用 PxPal 的 `POST /api/disks` 写入：
   - 成功的计入「成功新增」，失败的逐条列出原因（可修正后重新预览，已成功的不会重复新增）
   - 没有需要新增的记录时会提示「本次增量导入为 0 条」
3. 推送**只新增**：不修改、不删除 PxPal 已有记录；本地数据也不会因推送被改动。

**匹配与规则**

- 匹配：同一平台下，先按游戏 ID 匹配，再按规范化后的游戏名匹配；按数量消耗，支持同一游戏的多份副本。
- **拉取以 PxPal 为准**：本地匹配记录会被 PxPal 字段覆盖；本地独有记录保留。**推送只负责新增**：不会把本地对 PxPal 已有记录的修改写回原站，也不会删除任何记录。
- 同步由本软件本地服务代为请求 PxPal（避免浏览器跨域），需要运行程序的电脑能访问 PxPal 地址。
- 写入 PxPal 的新记录会带入本软件里填写的完整字段（版本、地区、成色、购入信息、出售/外借、特典、备注等）；未填写的字段按 PxPal 网页端默认值补齐：
  香港版（HONG_KONG）、二手（USED）、盒内齐全（CIB）、光盘/外盒完美成色（MINT）、说明书不适用（NA）、
  购买（PURCHASE）、购入日期为当天、币种 CNY、附加费用 0、未售出、未外借、无特典；其余信息可在 PxPal 里再调整。

## 添加游戏盘（先选游戏/封面，再填信息）

点 **「添加游戏盘」**（或空列表里的「添加游戏盘」）会**先打开搜索游戏库弹窗**；需要先搜索并选中一个带封面的游戏，再进入添加表单填写光盘信息（与 PxPal 的添加流程一致）：

1. 在搜索弹窗输入游戏名称并搜索。搜索支持两种方式：
   - **直连 IGDB（默认）**：不经过 PxPal，由本软件后端直接请求 IGDB。需要 Twitch 应用凭据：到 [dev.twitch.tv](https://dev.twitch.tv/console/apps) 创建应用（需先开启 Twitch 账号两步验证）后可获得 **Client ID / Client Secret**，填进搜索弹窗即可。
     - Client ID / Client Secret / 代理地址会自动保存到本机数据目录的 **`pxpal-config.json`**，下次打开搜索弹窗自动回填。该文件仅保存在本机，其中包含 Client Secret，请注意不要外传。
     - 也可以用环境变量 `IGDB_CLIENT_ID` / `IGDB_CLIENT_SECRET`；设置后两个输入框可以留空，直接点「搜索」即可。
     - **网络受限 / 大陆网络**：直连需要访问 Twitch 授权域名 `id.twitch.tv` 和 `api.igdb.com`，其中 `id.twitch.tv` 常被屏蔽或超时；可在 IGDB 面板填写代理。代理设置使用 **协议下拉（SOCKS5 / HTTP）+「代理地址和端口」**：例如 v2ray 选 SOCKS5，地址填 `127.0.0.1:1080`（配置文件中保存为 `socks5://127.0.0.1:1080`）；留空则使用环境变量 `HTTPS_PROXY` / `HTTP_PROXY`。如果浏览器能打开但本软件不能，通常是系统代理没有被后端使用，建议填写代理地址或使用 TUN 模式。
     - **「测试代理」按钮**：不输入搜索词也能测试。会分别检查到 `id.twitch.tv`、`api.igdb.com` 的连通性；若同时填了 Client ID / Secret，还会验证 Twitch 授权是否成功。失败时会明确提示是代理 / 网络问题、Twitch 授权问题还是凭据错误（如 `invalid client`）。
     - 点击「直连 IGDB 并搜索」但没有输入游戏名称时，会提示先输入游戏名称。
   - **通过 PxPal**：填写 PxPal 地址 + 登录 PIN，搜索走 PxPal 的 `/api/games?q=` 游戏库；地址保存在 `pxpal-config.json`，PIN 规则见上文「地址、PIN 与自动连接规则」。
2. 搜索结果带封面、游戏名、年份与平台；点一条结果（封面）后进入表单：
   - 自动填入 **游戏名称、游戏 ID、封面地址**
   - 平台下拉只列出该游戏可选平台，再选具体平台
   - 填写购买价格（必需）和版本、地区、成色、购入信息、特典、备注等其它字段，保存即可
3. 保存后记录只写入本软件本地；要同步到 PxPal 请再点「同步」→「从本软件同步到 PxPal」，在增量预览里确认后写入。

其它说明：

- 不想搜索 / 离线 / 游戏库不可达时，可点搜索弹窗底部 **「不搜索，手动填写」** 作为兜底，直接打开本地表单。
- 搜索到的游戏若不在发布版内置的 105 张封面里（或源码自行编译时 `covers/` 未放图片），封面会通过记录里的 `gameIconUrl` 加载（需联网）；加载失败时显示渐变色首字母封面，数据不受影响。
- 直连 IGDB 只需要 Twitch 凭据，不依赖 PxPal 服务在线；PxPal 游戏库仍需 PxPal 地址和 PIN。

## 配置文件与数据文件

本软件的数据统一保存在 exe 同目录（exe 目录不可写时自动改用 `%AppData%\PxPalCollection\`）：

- **`pxpal-data.json`**：收藏数据（format `pxpal-local-data` v2，含内部 id）。首次启动为空（0 条）；旧版 5 字段数据文件启动时会补齐缺省字段并写回。
- **`pxpal-config.json`**：统一配置文件，保存：
  - 窗口大小（`window.width` / `window.height`，默认 1320×880；最小化 / 最大化不覆盖普通大小）
  - PxPal 地址（`pxpal.baseUrl`；没有默认地址，首次填写并登录成功后保存）
  - 直连 IGDB 设置（`igdb.clientId` / `igdb.clientSecret` / `igdb.proxy`）
  - 文件缺失、损坏或窗口尺寸非法时回退默认值；旧版 `pxpal-window.json` 和 localStorage 中旧的 PxPal / IGDB 设置会自动迁移。配置文件仅保存在本机（Unix 权限 0600），其中包含 Client Secret，请不要外传。
- **`backups\pre-import-*.json`**：导入或从 PxPal 拉取前的自动备份（把备份文件当普通 JSON 导入即可还原），最多保留 20 份。
- **`avatar.png`**：从 PxPal `/api/avatar` 同步过来的 PSN 用户头像；不存在时界面显示应用图标兜底。
- 导出的 JSON 不含封面图片。**发布版 exe / zip 内置 105 张封面**（按 `游戏ID__平台` 去重）；**源码仓库不包含封面图片**，`covers/` 仅有 `README.txt` 说明，图片已在 `.gitignore` 中忽略。从源码重新编译时如需离线封面，请把 `游戏ID__平台.jpg` 放入 `covers/` 再构建；不放入也能编译运行，此时封面回退到 `gameIconUrl`（需联网），失败则显示渐变色首字母封面。
- 导出 CSV 为中文表头的完整字段（平台/版本/地区/成色/购入/售出/外借/特典/备注/总成本/净成本等，带 UTF-8 BOM），仅用于查看，不支持导入。

## 命令行参数（可选）

一般双击即可，不需要命令行。高级用法：

| 参数 | 说明 |
| --- | --- |
| `--port 17900` | 指定端口（默认自动选择 17890-17899 中的空闲端口） |
| `--data D:\data.json` | 指定数据文件路径 |
| `--browser` | 不使用内嵌窗口，改用系统默认浏览器打开页面 |
| `--no-open` | 不自动打开浏览器（`--browser` 模式或非 Windows 下有效） |
| `--open` | 在非 Windows 系统上强制打开浏览器（调试用） |

## 技术实现

- 单文件 exe：**Go** 编写，`CGO_ENABLED=0` 静态编译，Windows **GUI 子系统**（无控制台窗口）；通过 `github.com/jchv/go-webview2` 创建内嵌 WebView2 的原生程序窗口显示本地页面（WebView2Loader.dll 已内嵌进 exe，运行时只需系统装有 WebView2 Runtime）
- 资源通过 `go:embed` 进 exe：前端 HTML/CSS/JS、`covers/`（发布版含 105 张封面；源码仓库只有占位说明，自行编译时可放入封面图）、PxPal meta（可选项/中文标签）；不嵌入任何收藏记录
- 封面：从 PxPal 取回 case-front 图（含平台横幅，透明圆角转为就近填充后压缩为 JPEG），按 `游戏ID__平台` 做键；新增游戏若没有内置封面则回退到记录的 `gameIconUrl`；显示时统一放进 142:191 等高封面盒子（宽度随平台比例自适应）
- 程序窗口关闭后自动结束本地服务；界面不提供退出按钮，退出请直接关闭程序窗口（`--browser` 模式用任务管理器结束进程）；`/api/quit` 本地接口保留仅作调试
- 本地 HTTP 服务只监听 `127.0.0.1`；前端为原生 HTML/CSS/JS（无第三方库 / 无 CDN）
- 数据读写：启动时加载 `pxpal-data.json`，每次修改原子写回（临时文件 + 重命名）；配置文件同样原子写回
- 源码在 `pxpal-collection/` 目录：

```
pxpal-collection/
├── main.go              # 启动、端口选择、窗口/浏览器打开、HTTP 路由与 API
├── store.go             # 数据模型、校验、持久化、导入/导出、备份
├── sync.go              # 与 PxPal 双向同步（登录/拉取比对/推送增量匹配/头像请求）
├── igdb.go              # 直连 IGDB（Twitch Client Credentials + Apicalypse 查询/平台映射/代理/测试）
├── igdb_test.go         # IGDB 平台映射、封面地址单元测试
├── sync_test.go         # 增量匹配、请求体、拉取计划单元测试
├── window_windows.go    # 内嵌 WebView2 原生程序窗口（Windows，含窗口大小记录/恢复）
├── config.go            # 统一配置读写（pxpal-config.json：窗口 + PxPal 地址 + IGDB 设置）
├── config_test.go       # 配置读写 / 迁移 / 损坏回退单元测试
├── window_other.go      # 非 Windows：不使用内嵌窗口
├── msgbox_windows.go    # Windows 原生错误弹窗
├── msgbox_other.go
├── console_windows.go   # Windows 控制台辅助（GUI 构建未使用）
├── console_other.go
├── web/                 # index.html / style.css / app.js（嵌入 exe）
├── covers/              # 发布版内含 105 张封面；源码仓库只保留 README.txt（jpg 被 .gitignore 忽略）
├── meta.json            # PxPal 可选项/中文标签（嵌入 exe）
├── app.ico / app.manifest
├── rsrc_windows_amd64.syso   # 图标 + 清单资源
├── go.mod / go.sum      # Go 模块（依赖 go-webview2，纯 Go，无 CGo）
└── ...
```

重新编译（源码方式，需要 Go 1.22+ 和联网拉取依赖 `go-webview2`）：

```bash
cd pxpal-collection
go mod download
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags "-s -w -H=windowsgui" -o ../PxPalCollection.exe .
```

> 源码仓库的 `covers/` 不含封面图片，直接编译出的 exe 也不含离线封面（会自动回退到 `gameIconUrl` / 首字母封面）。发布版 exe / zip 是内嵌了 105 张封面的版本；如果需要从源码复现发布版，请先把封面图片放回 `covers/` 再构建。

本地接口一览（仅供调试）：`GET /api/ping`、`GET /api/records`、`POST /api/records`、
`PUT /api/records/{id}`、`DELETE /api/records/{id}`、`POST /api/import`、
`GET /api/export?format=json|csv`、`POST /api/sync/preview`、`POST /api/sync/apply`、
`POST /api/sync/pull/preview`、`POST /api/sync/pull/apply`、`POST /api/remote/login`、
`GET /api/remote/search`、`POST /api/igdb/search`、`POST /api/igdb/test`、
`GET/POST /api/igdb/config`、`GET/POST /api/pxpal/config`、`GET /api/avatar`、`POST /api/quit`。

## 已验证项（v1.0.0）

- Go 单元测试 / `go vet` 全部通过：增量匹配、推送请求体、拉取计划、IGDB 平台映射与封面地址、统一配置文件读写 / 迁移 / 损坏回退。
- 真实 PxPal 双向同步：空本地拉取 106 条（总成本 ¥39,218，封面全部命中发布版内置封面库）、再次拉取无增量；修改本地价格并添加本地独有记录后预览「更新 1 / 保留本地 1」，应用后恢复远端值且本地独有保留；推送预览只显示本地独有记录（未写入原站）；测试结束原站仍为 106 条。
- 添加游戏盘：先搜索游戏库再选封面，选中后自动带入名称 / 游戏 ID / 封面 / 平台并保存；直连 IGDB 与通过 PxPal 两种方式可切换；直连 IGDB 的代理测试、空查询提示、配置回填正常。
- 界面：PxPal 风格侧栏 / 主面板、状态与平台筛选、7 列网格（窄屏 4 列）、列表视图、右侧详情检查器（返回 / 编辑 / 删除 / Esc）、同步弹窗与搜索弹窗、空状态、深色主题、PSN 头像同步均验证通过；无 console 报错、无失败请求。
- 配置与窗口：窗口大小与 IGDB 设置写入同一 `pxpal-config.json` 且互不覆盖；旧 `pxpal-window.json` 与旧 localStorage 设置可迁移；窗口尺寸逻辑有单元测试。
- **说明**：以上运行测试在 Linux 环境用同一套 Go 源码 + 相同参数编译的 Linux 版完成；Windows exe 由同一源码交叉编译（含图标资源），未在真实 Windows 桌面环境运行验证（WebView2 窗口、资源管理器图标、窗口大小等 Windows 原生行为未实机验证）。
