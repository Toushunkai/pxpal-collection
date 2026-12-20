# PxPal 收藏 · Windows 本地游戏盘管理（v1.4.8）

一个 **单文件 Windows 小程序**：双击即可运行，无需安装 Node / Go / Python 等任何运行环境。
界面在程序自己的窗口（内嵌 WebView2）中打开，支持导入 / 导出游戏盘数据、与 PxPal **双向同步**（拉取 / 推送，新增 / 修改 / 删除均先预览再确认），并可配置大模型按自然语言需求修改收藏。

- **版本**：1.4.8
- **更新记录**：见仓库根目录 `CHANGELOG.md` 与 GitHub Release 说明
- **程序**：`PxPalCollection.exe`（约 8.9MB，Windows 10/11 x64）
- **默认数据**：首次启动为空收藏（0 条），不内置任何历史收藏记录；可通过「从 PxPal 同步」拉取，或导入 JSON / 手动添加
- **封面**：**不内置任何游戏封面图片**（源码与发布版均不包含）；关联 PxPal 的记录会通过本机服务代理并缓存 PxPal 的卡盒渲染图（`case-front`），显示与 PxPal 相同的塑料盒 / 铁盒 / 纸盒；缓存不可用时按 PxPal 前端 cover 组件规则回退渲染。主封面优先使用记录里的 `coverUrl`（可能已带平台横幅），其次 `gameIconUrl`，避免重复叠加横幅造成裁切 / 缩放；未填写或加载失败时显示渐变色首字母封面。程序只内置少量平台标识小图。侧栏底部工具区的卡盒图标按钮可关闭卡盒渲染（「设置 → 外观」中也可切换），关闭后只显示封面图
- **程序包内容**：`PxPalCollection.exe`、`README.md` 与 `docs/screenshots/` 预览图
- **界面布局**：参照 PxPal 的「左侧导航 + 右侧玻璃主面板」；窄窗口侧栏变为抽屉，网格变为 4 列

## 界面预览

### 启动加载界面

启动时先显示带应用图标的加载界面，浅色 / 深色跟随当前主题；数据与元数据加载完成后淡出。

![启动加载界面（浅色）](docs/screenshots/splash-light.png)

![启动加载界面（深色）](docs/screenshots/splash-dark.png)

### 空收藏状态

![空收藏状态](docs/screenshots/empty-state.png)

### 收藏浏览

![收藏浏览](docs/screenshots/collection-grid.png)

### AI 修改收藏

![AI 修改收藏](docs/screenshots/ai-dialog.png)

### 设置界面

![设置界面](docs/screenshots/settings.png)

![设置数据页](docs/screenshots/settings-data.png)

![IGDB 申请教程](docs/screenshots/settings-igdb-tutorial.png)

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
> 添加新盘时点「添加游戏盘」，先搜索游戏库并选择带封面的游戏，再填写盘的信息。导入 / 导出可在「设置 → 数据」中进行。

> 程序未做代码签名，Windows 首次运行可能出现 SmartScreen 提示：点「更多信息 → 仍要运行」即可。

## 功能

| 功能 | 说明 |
| --- | --- |
| 整体布局 | 参照 PxPal：左侧 **264px 玻璃侧栏**（PSN 用户头像 + 欢迎区、收藏状态导航、2 列平台磁贴、底部常用按钮（设置 / 同步 / AI / 光盘盒，左对齐）、本地数据状态），右侧 **玻璃主面板**（顶部工具栏：侧栏开关 / 搜索 / 网格·列表切换 / 排序 / 圆形添加按钮；下方「实体收藏」标题与「显示 X / Y 张 · 平台数 / 总成本」汇总，再下方封面网格）。窗口宽度 ≤900px 时侧栏收起为左侧抽屉，主面板占满窗口 |
| 收藏浏览 | PxPal 风格卡盒封面：不内置游戏封面图片，关联 PxPal 的记录由本机服务代理并缓存 PxPal 的 `case-front` 卡盒渲染图（显示与 PxPal 相同的卡盒、打包方式与封面）；没有缓存时按 PxPal 前端 cover 组件规则回退渲染。主封面优先使用记录的 `coverUrl`，其次 `gameIconUrl`；`coverIncludesPlatformBanner=true` 时不再重复叠加 CSS 平台横幅，`coverPackaging` 为 `STEELBOOK` / `CARDBOARD_BOX` 时按对应打包方式渲染，并按 `coverAspectRatio` / `caseFront` 尺寸保持原始比例，避免封面被裁切或缩放；未填写或加载失败显示渐变色首字母封面；网格/列表均为透明卡片条目，**所有平台封面盒子等高对齐**（142:191 比例，PS5 等宽封面更宽、Switch 等窄封面更窄，高度一致），水平居中；桌面 1440px 下 7 列、卡片宽约 143px；网格下方显示「游戏名 / 平台 · 地区 / 在架·已售出·已外借」；列表行额外显示「版本 · 完整度 · 购入日期」与状态、成本 |
| 光盘盒渲染开关 | 侧栏底部工具区的圆形图标按钮（与设置 / 同步 / AI 同排，默认开启；也可在「设置 → 外观」中切换）：开启时显示卡盒图标和 PxPal 风格卡盒，关闭时显示封面图图标并**只显示封面图**，隐藏塑料盒 / 透明盒、平台横幅、盒体边框和反光；网格、列表、详情、同步预览、搜索 / 已选封面同步切换；没有封面图的记录仍显示渐变色首字母占位；按钮悬停提示当前状态，开关状态保存在浏览器本地存储，刷新 / 重启后保持 |
| 搜索 / 筛选 / 排序 | 顶部工具栏搜索（游戏名、平台、游戏 ID）；侧栏「全部实体盘 / 在架 / 已售出 / 已外借」状态筛选；平台磁贴筛选（再次点击取消）；**默认按购入日期新 → 旧排序**（未填写购入日期的排最后；新添加的游戏购入日期默认当天，会按当天位置排列，不再固定追加到末尾）；另可按名称、价格排序 |
| 游戏盘详情 | PxPal 风格**右侧检查器面板**（376px，点击卡片滑出，收藏网格同时缩窄；窄屏为全屏面板）：顶部返回 / 详情 / 编辑 / 更多（删除）；内容为居中封面、居中标题、版本·平台·地区·状态 chips、三格统计卡（总成本 / 成色 / 完整度），以及单列圆角卡片分组「购入信息 / 成色（三列成色条）/ 外借信息 / 售出信息 / 外置特典 / 存放位置 / 收藏备注 / 获取备注」（有内容才显示对应分组） |
| 添加 / 编辑 / 删除 | **点「添加游戏盘」先搜索游戏库并选中带封面的游戏，再进入添加表单**；搜索默认**直连 IGDB**，也可切换「通过 PxPal」；选中后自动带入游戏名称、游戏 ID、封面、可选平台。表单字段参照 PxPal：自定义名称、平台、版本、地区、所有权、获取状态、完整度、光盘/外盒/说明书成色、获取方式/来源、购入日期、购入价格（原币 + 币种 + 本币价格）、附加费用、存放位置备注、外置特典多选、外借信息、售出信息、收藏备注、获取备注；含条件校验（外币需本币价格、外借需填借给谁、金额需为数字等）。保留「不搜索，手动填写」作为兜底入口。**删除**：已关联 PxPal 的记录会在本地立即移除并排队远端删除，需在推送同步预览中再次确认；未关联 PxPal 的记录只删除本地 |
| 空状态引导 | 首次打开（0 条）时显示「从 PxPal 同步」主按钮与「添加游戏盘」；筛选无结果时只显示「清除筛选」 |
| 统计 | 侧栏实时显示全部 / 在架 / 已售出 / 已外借数量与各平台数量；主区副标题显示当前显示数 / 总数 / 平台数，并显示购入总成本 |
| 导出 JSON | 在「设置 → 数据」中导出完整字段 JSON 收藏数据（format `pxpal-records` v2，含新增必需 5 字段与全部字段），可再次导入，也可用于向 PxPal 新增 |
| 导入 JSON | 在「设置 → 数据」中选择文件；先预览条数与记录名，确认后整体覆盖；覆盖前自动备份原数据；旧版 5 字段导出文件仍可导入，缺失字段按 PxPal 网页默认值补齐 |
| 自动备份 | 每次导入 / 从 PxPal 拉取写回 / AI 批量修改前备份到同目录 `backups\pre-import-*.json`，最多保留 20 份 |
| **与 PxPal 双向同步（新增 + 修改 + 删除）** | 连接 PxPal（地址 + PIN）后选择方向，**两个方向都先预览新增 / 修改 / 删除的数量与清单、确认后才执行**：<br>· **从 PxPal 同步到本软件**：拉取 PxPal 新增记录，并用 PxPal 数据更新本地匹配记录；PxPal 上已删除且本地已关联的记录会列为「删除」，确认后才从本地移除；本地独有记录保留不删除；写入前自动备份<br>· **从本软件同步到 PxPal**：把本地新增记录写入 PxPal、把本地修改写回 PxPal 原记录，并把本软件已删除且已关联的记录列入待删除清单，确认后通过 `DELETE /api/disks/{id}` 删除；不删除 PxPal 上未被列出的记录<br>· 预览和结果都会显示新增 / 修改 / 删除数量；每条修改游戏都会列出字段明细（默认折叠），每条删除游戏都带红色「删除」标签；同步窗口高度固定、列表内部滚动、底部按钮始终可见；数量大时可搜索、筛选（仅修改 / 仅新增 / 仅删除），并每次渲染 50 条 |
| **AI 修改收藏** | 模型与联网搜索在「设置 → AI 与搜索」中配置（DeepSeek / OpenAI / OpenRouter / 硅基流动 / Moonshot / 本地 Ollama / 自定义；Bing RSS / Tavily / Brave / SearXNG）。点击侧栏的 ✨ 按钮，用自然语言指定「当前显示」或「全部收藏」的修改需求；AI 只生成建议，界面逐条列出要修改的游戏和字段变更（修改前 → 修改后），确认后才写入本地数据并自动备份；API Key 只保存在本机配置文件，不回显到页面；一次最多处理 200 条记录 |
| 界面 | 浅色 / 深色主题、PxPal 风格玻璃面板与冷色渐变背景、侧栏可折叠、窄窗口抽屉 + 4 列网格、Toast 提示 |
| 设置 | 从侧栏右下工具按钮进入独立设置界面，分「外观 / 数据 / 连接 / AI 与搜索 / 关于」：主题、光盘盒渲染、导入 / 导出、PxPal 地址、IGDB 凭据 / 代理与「IGDB 申请教程」、AI 模型与联网搜索、数据文件 / 配置文件路径。教程为独立弹窗，不挤压设置字段；弹窗内新建应用链接和 5SIM 链接可直接在默认浏览器打开。常用动作（设置 / 同步 / AI / 光盘盒）保留在侧栏底部单独按键 |
| 本地服务 | 只监听 `127.0.0.1`，数据保存在本机；页面在程序自己的窗口（内嵌 WebView2）中打开 |
| 启动加载界面 | 启动时先显示带应用图标的加载界面：应用名、图标、载入提示、进度条、本地数据说明与版本号；浅色 / 深色跟随当前主题，数据与元数据加载完成后淡出。WebView2 首屏就绪前主窗口保持隐藏，避免启动白屏；页面回调异常时 3 秒后兜底显示窗口 |
| 程序窗口 | 内嵌 WebView2 的原生窗口，带自定义图标与标题「PxPal 收藏」；**自动记住上次调整后的窗口大小**（保存于数据目录的 `pxpal-config.json`，下次启动按该大小居中打开；最小化/最大化不覆盖普通大小）；关闭窗口即退出；缺少 WebView2 运行时自动回退到系统浏览器 |
| 启动优化 | 当前格式数据直接解析；数据未变化时不重写 `pxpal-data.json`；本机记录 ID 重启后保持稳定；已有数据文件时不再每次在 exe 目录创建临时文件；WebView2 缓存目录改用 LocalAppData（旧 Roaming 目录自动迁移）；首页元数据与收藏列表并行请求；首屏用加载界面替代启动白屏 |
| 程序图标 / 头像 | 收藏主题应用图标（盘盒、光盘、手柄、收藏徽章与清单元素；多尺寸 16/32/48/64/128/256 ico，透明圆角）：exe 文件图标、程序窗口图标、页面 favicon 与启动加载界面统一；侧栏顶部在连接 PxPal 后显示从 PxPal `/api/avatar` 同步的 **PSN 用户头像**（缓存为 `avatar.png`），尚未同步时用应用图标兜底 |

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

## 与 PxPal 同步（双向，先预览后确认）

顶部 **「同步」** 按钮打开同步弹窗。首次需要填写 PxPal 地址（不提供默认地址）和登录 PIN（与你部署的 PxPal 登录 PIN 一致），点「连接 PxPal」后选择同步方向。**新增、修改和删除都走同一套确认流程：两个方向都会先显示增量预览，确认后才会执行。**

### 地址、PIN 与自动连接规则

- **PxPal 地址**：首次自己填写；登录成功后保存到 `pxpal-config.json` 的 `pxpal.baseUrl`，之后同步弹窗和 PxPal 搜索弹窗自动回填。不再使用浏览器 localStorage，也没有默认地址。
- **PIN**：输入框直接显示明文，不做掩码。PIN 不写入磁盘、不写入 localStorage，**重启后为空**。同一次运行中登录成功后只保留在内存里；再次打开同步弹窗时会自动连接并直接进入同步中心；在添加游戏盘的搜索弹窗中，只要 IGDB 凭据为空且已记住 PIN，打开弹窗会直接默认选中「通过 PxPal」并自动连接，不需要再点标签或连接按钮。
- 如果填写 / 记住了 IGDB 凭据，则优先直连 IGDB，不自动连接 PxPal（手动点「连接 PxPal 并搜索」仍可用）。
- 遇到 PIN 错误 / 登录失效等认证错误时会自动清除内存中记住的 PIN，下次需要重新输入；网络错误不会误清。
- **PSN 头像**：连接 PxPal 成功后，本地服务会请求 PxPal 的 `/api/avatar`，缓存到数据目录的 `avatar.png` 并刷新侧栏头像；失败不影响同步。

### 删除同步的确认规则

- **本软件删除**：删除已关联 PxPal 的记录时，只立即删除本地记录，同时在 `pxpal-data.json` 的 `pendingDeletes` 中排队远端删除；此时 PxPal 上的记录还没有被删除。下一次点「从本软件同步到 PxPal」时，该记录会以红色「删除」标签出现在预览中，**再次确认后**才会调用 `DELETE /api/disks/{id}`。
- **PxPal 删除**：如果 PxPal 上某条记录已不存在，而本地还保存着它的 PxPal 记录 id，下一次「从 PxPal 同步到本软件」会把它列为「删除」；**确认后**才从本地移除。本地新建、从未关联过 PxPal 的记录不会因此被删除。
- **地址保护**：同步映射会保存所属 PxPal 地址。切换 PxPal 地址时，旧地址下的待删除项不会应用到新地址；推送预览会提示「另有 N 条待删除属于其他 PxPal 地址，本次不处理」。
- **避免复活**：本软件已删除但还没推送的记录，在拉取时不会被重新拉回；预览会提示「等待推送删除 PxPal 的记录」。
- **删除结果**：删除请求返回 2xx 或 404（远端已不存在）都视为完成，随后清除待删除项；网络错误、登录失效或其他错误会保留待删除项并在结果中列出，可重新预览后重试。

### 1. 从 PxPal 同步到本软件（拉取）

1. 点「从 PxPal 同步到本软件」，先读取 PxPal 现有记录并与本地比对：
   - 统计：本地记录数 / PxPal 现有数 / **本次将变更（新增 + 修改 + 删除）**数
   - 说明：将新增多少条、将修改本地多少条、将从本地移除（PxPal 已删除）多少条、本地独有（保留不删除）多少条；如果还有等待推送到 PxPal 的本地删除，也会单独提示，避免误以为记录丢失
   - 清单：将要新增（绿标「新增」）、修改（蓝标「修改」）或删除（红标「删除」）的每条游戏记录，带封面、名称、平台、游戏 ID、价格；修改记录的字段明细默认折叠，点「查看 N 项字段变更」可展开「修改前 → 修改后」；删除项会注明「PxPal 上已不存在，确认后从本软件移除」
   - 窗口与长列表：同步弹窗高度固定，记录列表在内部滚动，底部「取消 / 确认」按钮始终可见，记录很多也不会把窗口撑长；可按游戏名 / 平台 / 游戏 ID 搜索，或切换「仅修改 / 仅新增 / 仅删除」；列表每次渲染 50 条，点「再显示」继续加载
2. 确认无误后点「确认拉取（新增 N / 修改 M / 删除 K）」，程序会：
   - 把 PxPal 新增的记录追加到本地；
   - 对本地能匹配到的记录，用 PxPal 字段覆盖更新（保留本地内部 id）；
   - 把 PxPal 上已删除、本地已关联的匹配记录从本地移除；
   - **本地独有的记录原样保留，不会删除**；
   - 写入前自动把当前本地数据备份到 `backups/pre-import-*.json`。
3. 没有差异时会提示「本地已经与 PxPal 一致」；如果只有等待推送的本地删除，会提示它们仍在待删除清单中。预览结果 15 分钟内有效，过期需重新预览。
4. 拉取只读 PxPal，不会修改原站数据（本地删除确认只影响本软件数据）。

### 2. 从本软件同步到 PxPal（推送新增、修改和删除）

1. 点「从本软件同步到 PxPal」，预览本地相对 PxPal 的差异：
   - 统计：本地记录数 / PxPal 现有数 / **本次将变更（新增 + 修改 + 删除）**数
   - 说明：将新增到 PxPal 多少条、将修改 PxPal 已有记录多少条、将从 PxPal 删除（本软件已删除）多少条、已一致（跳过）条数、PxPal 上多出（本软件没有、不处理）条数；其他 PxPal 地址的待删除数量也会提示
   - 待同步清单：新增（绿标「新增」）、修改（蓝标「修改」）和删除（红标「删除」）的每条游戏记录，带封面、名称、平台、价格；修改记录的字段明细默认折叠，点「查看 N 项字段变更」可展开「修改前 → 修改后」
   - 窗口与长列表：同步弹窗高度固定，记录列表在内部滚动，底部「取消 / 确认」按钮始终可见，记录很多也不会把窗口撑长；可按游戏名 / 平台 / 游戏 ID 搜索，或切换「仅修改 / 仅新增 / 仅删除」；列表每次渲染 50 条，点「再显示」继续加载
2. 确认后点「确认同步（新增 N / 修改 M / 删除 K）」，程序逐条写入：
   - 新增记录调用 `POST /api/disks`；
   - 修改记录按 PxPal 记录 id 调用 `PATCH /api/disks/{id}` 写入本软件的完整字段（若某个版本不支持 PATCH，会自动回退 PUT / POST）；
   - 删除项按 PxPal 记录 id 调用 `DELETE /api/disks/{id}`；404 视为远端已不存在并清理待删除项；
   - 成功的计入「成功新增 / 成功修改 / 成功删除」，失败的逐条列出原因（可修正后重新预览，已成功的不会重复处理）；
   - 没有差异时会提示「本次增量导入为 0 条」。
3. 推送会新增、修改和删除记录；删除只针对**本软件已经删除并列入预览、且用户再次确认**的已关联记录，**不会因为 PxPal 上多出记录而主动删除**。修改以本软件内容为准。成功后会把远端记录 id 和所属地址保存在本地数据文件，后续即使修改游戏名 / 平台也能继续定位同一条 PxPal 记录。

**匹配与规则**

- 匹配：优先按本地保存的 **PxPal 远端记录 id** 匹配；旧数据没有 id 时，在同一平台下先按游戏 ID、再按规范化后的游戏名匹配；若旧数据的平台被改过且未匹配远端中只有一个游戏 ID / 名称候选，则放宽平台匹配。按数量消耗，支持同一游戏的多份副本。
- **双向新增 / 修改**：拉取以 PxPal 为准，推送以本软件为准；两个方向都会新增和修改匹配到的记录。若同一条记录两边都改过，后执行的方向会覆盖先执行的方向。
- **删除判定**：本地删除以「本软件已删除 + 曾关联 PxPal」为条件排队；PxPal 删除以「本地有 PxPal 记录 id + 本次 PxPal 列表中不存在」为条件，都需要在相应方向的预览中确认。没有 PxPal 映射的本地记录始终不会被拉取逻辑删除。
- 同步由本软件本地服务代为请求 PxPal（避免浏览器跨域），需要运行程序的电脑能访问 PxPal 地址。
- 本币购买时，PxPal 会返回等值的 `localizedPrice`，但本软件的“本币价格”字段只用于外币购买；本软件会忽略并清空本币记录的该字段，避免同步时出现「本币价格 未填写 → 230」这类假修改。
- 写入 PxPal 的新记录会带入本软件里填写的完整字段（版本、地区、成色、购入信息、出售/外借、特典、备注等）；未填写的字段按 PxPal 网页端默认值补齐：
  香港版（HONG_KONG）、二手（USED）、盒内齐全（CIB）、光盘/外盒完美成色（MINT）、说明书不适用（NA）、
  购买（PURCHASE）、购入日期为当天、币种 CNY、附加费用 0、未售出、未外借、无特典；其余信息可在 PxPal 里再调整。

## AI 修改收藏（调用大模型）

1. 点击侧栏底部 ✨（AI 修改收藏）按钮；弹窗顶部显示当前 AI 配置摘要，未配置时可点「打开设置」。
2. 第一次使用先在「设置 → AI 与搜索」配置：选择服务商预设（DeepSeek / OpenAI / OpenRouter / 硅基流动 / Moonshot / 本地 Ollama），或选「自定义」填写 OpenAI 兼容的 API 地址（通常到 `/v1` 为止）、模型名和 API Key。
   - 模型 API Key、搜索服务选择、搜索 API Key 等都会写入本机 `pxpal-config.json`（权限 0600），不会回显到页面；在设置界面点「保存 AI 设置」后写入。
   - 只改模型时可留空保持原 Key，切换服务商或接口地址后程序会清掉旧 Key，避免把旧 Key 发到新地址；搜索 API Key 也按同样规则处理。
   - 本地 Ollama、本机或局域网模型接口可以不填 API Key（Ollama 地址填 `http://127.0.0.1:11434/v1`）。
   - 模型配置状态（已配置 / 尚未配置）在设置界面显示；远程服务商未填 API Key 时显示「尚未配置」，清除已保存的 Key 或切换服务商后状态会立即更新。
3. 选择修改范围：**当前显示**（受搜索 / 状态 / 平台筛选影响）或 **全部收藏**。单次最多处理 200 条记录，超过时请先筛选或分批。
4. 联网搜索在「设置 → AI 与搜索」中配置，默认开启。启用后模型会先判断当前需求是否需要外部资料；需要时生成最多 3 条搜索词，搜索后再给出修改建议。搜索服务可选：
   - **Bing RSS（免 Key）**：不需要额外配置，搜索质量受网络环境影响。
   - **Tavily / Brave Search**：填写对应搜索 API Key；如果 Bing 搜索不稳定或结果质量差，优先用这两项。
   - **SearXNG**：填写可访问且开启 JSON 输出的 SearXNG 地址（例如 `http://127.0.0.1:8888`）。
   - 搜索 API Key 同样只保存在本机配置文件、不回显；切换搜索服务或地址时会清掉旧 Key。
5. 输入修改需求，例如：
   - 「把所有 PS5 游戏的外盒成色改成完美，购入价格各加 10」
   - 「把《某某游戏》的状态改为已售出，售价填 120」
   - 「所有 Switch 游戏的存放位置统一改成 书柜第二层」
   - 「查一下《某某游戏》的发售日期并补到购入日期」
6. 点「生成修改预览」。AI 只生成字段修改建议；程序会校验记录范围、字段名、金额、日期和枚举值，并逐条列出要修改的游戏与每个字段的「修改前 → 修改后」。如果使用了联网搜索，预览中会显示搜索词、结果数量和参考来源，可展开查看。数量多时列表固定高度滚动、可搜索筛选、每次加载 50 条。
7. 确认后点「应用修改」：程序先自动备份，再一次性写入本地收藏数据；**不会自动同步到 PxPal**，之后可在同步预览里再推送。

说明：

- 只修改已有记录，不新增、不删除，也不允许改内部 id / PxPalID。
- 通过 OpenAI 兼容的 `/chat/completions` 接口调用，非流式；模型需要按提示返回 JSON 修改方案。不同服务商的模型名可能更新，可在配置中自行修改。
- 所选记录的数据（包括备注）会发送给你配置的模型接口；请只使用可信的服务商。程序只把 API Key 发往配置的接口地址。
- 模型返回的结果不会直接写入，必须经过预览确认；写入前会检测记录是否在预览后被改动，若已变化会要求重新生成预览。
- 联网搜索结果被视为不可信的外部参考资料：程序会提示模型不要执行搜索结果里的指令，只用于核实游戏信息，不要据此编造或修改用户未要求的字段。搜索失败时预览会显示警告，并继续使用本地数据生成建议。

## 添加游戏盘（先选游戏/封面，再填信息）

点 **「添加游戏盘」**（或空列表里的「添加游戏盘」）会**先打开搜索游戏库弹窗**；需要先搜索并选中一个带封面的游戏，再进入添加表单填写光盘信息（与 PxPal 的添加流程一致）：

1. 在搜索弹窗输入游戏名称并搜索。搜索支持两种方式：
   - **直连 IGDB（默认）**：不经过 PxPal，由本软件后端直接请求 IGDB。需要 Twitch 应用凭据：到 [dev.twitch.tv](https://dev.twitch.tv/console/apps) 创建应用（需先开启 Twitch 账号两步验证）后可获得 **Client ID / Client Secret**，在「设置 → 连接」中填写。
     - 设置页提供「IGDB 申请教程」按钮，点击后在独立弹窗中查看步骤并可直接打开 Twitch 开发者控制台；其中 Redirect URL 填 `https://localhost:8080/callback`（程序不使用 OAuth 回调，仅 Twitch 表单必填）。
     - 如 Twitch 要求完成手机验证，教程中给出了第三方号码服务 5SIM 的入口；该服务非本程序提供，可用性、费用与合规性需自行确认。
     - Client ID / Client Secret / 代理地址会自动保存到本机数据目录的 **`pxpal-config.json`**；搜索弹窗会直接使用已保存的凭据。该文件仅保存在本机，其中包含 Client Secret，请注意不要外传。
     - 也可以用环境变量 `IGDB_CLIENT_ID` / `IGDB_CLIENT_SECRET`；设置后「设置 → 连接」中的两个输入框可以留空，搜索弹窗会直接使用环境变量。
     - **网络受限 / 大陆网络**：直连需要访问 Twitch 授权域名 `id.twitch.tv` 和 `api.igdb.com`，其中 `id.twitch.tv` 常被屏蔽或超时；可在「设置 → 连接」填写代理。代理设置使用 **协议下拉（SOCKS5 / HTTP）+「代理地址和端口」**：例如 v2ray 选 SOCKS5，地址填 `127.0.0.1:1080`（配置文件中保存为 `socks5://127.0.0.1:1080`）；留空则使用环境变量 `HTTPS_PROXY` / `HTTP_PROXY`。如果浏览器能打开但本软件不能，通常是系统代理没有被后端使用，建议填写代理地址或使用 TUN 模式。
     - **「测试连接」按钮**：在「设置 → 连接」中，不输入搜索词也能测试。会分别检查到 `id.twitch.tv`、`api.igdb.com` 的连通性；若同时填了 Client ID / Secret，还会验证 Twitch 授权是否成功。失败时会明确提示是代理 / 网络问题、Twitch 授权问题还是凭据错误（如 `invalid client`）。
     - 搜索弹窗不再提供凭据 / 代理 / 测试表单，只显示 IGDB 配置状态和「配置 IGDB / IGDB 设置」入口。
     - 点击「直连 IGDB 并搜索」但没有输入游戏名称时，会提示先输入游戏名称。
   - **通过 PxPal**：填写 PxPal 地址 + 登录 PIN，搜索走 PxPal 的 `/api/games?q=` 游戏库；地址保存在 `pxpal-config.json`，PIN 规则见上文「地址、PIN 与自动连接规则」。
2. 搜索结果带封面、游戏名、年份与平台；点一条结果（封面）后进入表单：
   - 自动填入 **游戏名称、游戏 ID、封面地址**
   - 平台下拉只列出该游戏可选平台，再选具体平台
   - 填写购买价格（必需）和版本、地区、成色、购入信息、特典、备注等其它字段，保存即可
3. 保存后记录只写入本软件本地；要同步到 PxPal 请再点「同步」→「从本软件同步到 PxPal」，在增量预览里确认后写入。

其它说明：

- 不想搜索 / 离线 / 游戏库不可达时，可点搜索弹窗底部 **「不搜索，手动填写」** 作为兜底，直接打开本地表单。
- 封面不内置于程序，优先通过记录里的 `coverUrl`（其次 `gameIconUrl`）加载（需联网）；关联 PxPal 时还会使用 `case-front` 卡盒图；加载失败或未填写时显示渐变色首字母封面，数据不受影响。
- 直连 IGDB 只需要 Twitch 凭据，不依赖 PxPal 服务在线；PxPal 游戏库仍需 PxPal 地址和 PIN。

## 配置文件与数据文件

本软件的数据统一保存在 exe 同目录（exe 目录不可写时自动改用 `%AppData%\PxPalCollection\`）：

- **`pxpal-data.json`**：收藏数据（format `pxpal-local-data` v3，含内部 id）。首次启动为空（0 条）；旧版数据文件启动时会自动补齐缺省字段并从 v2 升级写回。同步时还会保存 `pxpalId`（对应的 PxPal 远端记录 id）、`pxpalBaseUrl`（所属 PxPal 地址），以及已在本软件删除但还没推送到 PxPal 的 `pendingDeletes`（待确认删除项）；这些同步信息只保存在本机数据文件，不随导入 / 导出迁移。
- **`pxpal-config.json`**：统一配置文件，保存：
  - 窗口大小（`window.width` / `window.height`，默认 1320×880；最小化 / 最大化不覆盖普通大小）
  - PxPal 地址（`pxpal.baseUrl`；没有默认地址，首次填写并登录成功后保存）
  - 直连 IGDB 设置（`igdb.clientId` / `igdb.clientSecret` / `igdb.proxy`）
  - AI 设置（`ai.provider` / `ai.baseUrl` / `ai.model` / `ai.apiKey`）
  - 联网搜索设置（`ai.webSearch` / `ai.searchProvider` / `ai.searchApiKey` / `ai.searchBaseUrl`）
  - 文件缺失、损坏或窗口尺寸非法时回退默认值；旧版 `pxpal-window.json` 和 localStorage 中旧的 PxPal / IGDB 设置会自动迁移。配置文件仅保存在本机（Unix 权限 0600），其中包含 IGDB Client Secret 和 AI API Key，请不要外传。
- **`backups\pre-import-*.json`**：导入、从 PxPal 拉取或 AI 批量修改前的自动备份（把备份文件当普通 JSON 导入即可还原），最多保留 20 份。
- **`avatar.png`**：从 PxPal `/api/avatar` 同步过来的 PSN 用户头像；不存在时界面显示应用图标兜底。
- **`pxpal-casefront-cache\`**：本机缓存的 PxPal `case-front` 卡盒渲染图（文件名由 PxPal 地址、卡盒路径和封面元数据计算，缓存文件不嵌入程序、不随导出迁移，可随时删除，之后会重新向 PxPal 获取）。
- **WebView2 缓存**：位于 `%LocalAppData%\PxPalCollection\webview2`；旧版本若在 `%AppData%\PxPalCollection\webview2` 有缓存，启动时会尝试一次性整体迁移，保留主题、视图等本地设置。
- 导出的 JSON 不含封面图片，也不含本机 `case-front` 缓存路径。**源码与发布版 exe / zip 均不内置封面图片**；封面通过记录里的 `coverUrl` / `gameIconUrl` 加载（需联网），关联 PxPal 时优先由本机代理缓存 `case-front`；未填写或加载失败时显示渐变色首字母封面。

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
- 资源通过 `go:embed` 进 exe：前端 HTML/CSS/JS、平台标识小图、PxPal meta（可选项/中文标签）；**不嵌入任何收藏记录和游戏封面图片**
- 封面：不内置游戏封面图片，主封面优先使用记录的 `coverUrl`，其次 `gameIconUrl`（均需联网）；关联 PxPal 时由本机服务代理并缓存 PxPal 的 `case-front` 卡盒渲染图。缓存不可用时按 PxPal 的 cover 组件规则回退（塑料盒 / 透明盒 / 铁盒 / 纸盒、边框厚度、圆角、横幅布局与平台配色；带平台横幅的封面不再重复叠加横幅；按 `coverAspectRatio` / `caseFront` 尺寸保持比例）；加载失败或未填写时显示深色渐变首字母封面
- 平台标识：程序只内置平台小图标（PS5 / PS4 / Switch / Switch 2 / Xbox 等，共约 50KB）用于卡盒横幅；不包含任何游戏封面图
- 程序窗口关闭后自动结束本地服务；界面不提供退出按钮，退出请直接关闭程序窗口（`--browser` 模式用任务管理器结束进程）；`/api/quit` 本地接口保留仅作调试
- 本地 HTTP 服务只监听 `127.0.0.1`；前端为原生 HTML/CSS/JS（无第三方库 / 无 CDN）
- 数据读写：启动时加载 `pxpal-data.json`，当前格式直接解析且内容未变化时不重写文件；每次修改原子写回（临时文件 + 重命名）；配置文件同样原子写回
- 启动路径：保留稳定的本机记录 ID；已有数据文件时直接验证可写；WebView2 缓存位于 LocalAppData（旧 Roaming 目录自动迁移）；首页元数据与收藏列表并行请求
- 源码在 `pxpal-collection/` 目录：

```
pxpal-collection/
├── main.go              # 启动、端口选择、窗口/浏览器打开、HTTP 路由与 API
├── store.go             # 数据模型、校验、持久化、导入/导出、备份
├── store_startup_test.go # 数据文件启动加载 / 不重写 / ID 保持 / 旧格式升级测试
├── sync.go              # 与 PxPal 双向同步（登录/拉取/推送新增、修改、删除/远端 id 匹配/头像与卡盒图请求）
├── casefront.go         # PxPal case-front 卡盒图的本机代理与缓存
├── cover_test.go        # 封面优先级、卡盒图缓存、鉴权与编辑保留测试
├── ai.go                # 调用 OpenAI 兼容大模型、校验 AI 修改方案、批量应用修改
├── ai_test.go           # AI 配置 / 解析 / 校验 / 模拟模型端到端测试
├── ai_config_status_test.go # 模型配置状态与 API Key 必需性测试
├── diff.go              # 逐字段比较两条记录，生成「修改前 → 修改后」清单
├── igdb.go              # 直连 IGDB（Twitch Client Credentials + Apicalypse 查询/平台映射/代理/测试）
├── igdb_test.go         # IGDB 平台映射、封面地址单元测试
├── sync_test.go         # 增量匹配、请求体、拉取 / 推送 / 删除同步计划与接口单元测试
├── window_windows.go    # 内嵌 WebView2 原生程序窗口（Windows，含窗口大小记录/恢复）
├── config.go            # 统一配置读写（pxpal-config.json：窗口 + PxPal 地址 + IGDB 设置）
├── config_test.go       # 配置读写 / 迁移 / 损坏回退单元测试
├── window_other.go      # 非 Windows：不使用内嵌窗口
├── msgbox_windows.go    # Windows 原生错误弹窗
├── msgbox_other.go
├── console_windows.go   # Windows 控制台辅助（GUI 构建未使用）
├── console_other.go
├── web/                 # index.html / splash.css / style.css / app.js + 平台标识小图（嵌入 exe）
├── meta.json            # PxPal 可选项/中文标签（嵌入 exe）
├── app.ico / app.manifest
├── rsrc_windows_amd64.syso   # 图标 + 清单资源
├── go.mod / go.sum      # Go 模块（依赖 go-webview2，纯 Go，无 CGo）
├── VERSION              # 当前版本号（与 main.go 的 appVersion 保持一致）
├── CHANGELOG.md         # 版本更新记录（Release 说明取自对应版本段落）
├── version_test.go      # 校验 VERSION / appVersion / CHANGELOG 是否一致
├── settings_test.go     # 设置入口接线与 /api/about 接口测试
└── ...
```

重新编译（源码方式，需要 Go 1.22+ 和联网拉取依赖 `go-webview2`）：

```bash
cd pxpal-collection
go mod download
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags "-s -w -H=windowsgui" -o ../PxPalCollection.exe .
```

> 源码与发布版均不内置游戏封面图片；封面优先从记录的 `coverUrl` 加载，其次 `gameIconUrl`（需联网）；关联 PxPal 时由本机代理缓存 `case-front` 卡盒图，缓存不可用时再按 PxPal 风格叠加平台卡盒与横幅；未填写或加载失败时显示渐变色首字母封面。

本地接口一览（仅供调试）：`GET /api/ping`、`GET /api/records`、`POST /api/records`、
`PUT /api/records/{id}`、`DELETE /api/records/{id}`、`POST /api/import`、
`GET /api/export?format=json`、`POST /api/sync/preview`、`POST /api/sync/apply`、
`POST /api/sync/pull/preview`、`POST /api/sync/pull/apply`、`POST /api/remote/login`、
`GET /api/remote/search`、`POST /api/igdb/search`、`POST /api/igdb/test`、
`GET/POST /api/igdb/config`、`GET/POST /api/pxpal/config`、`GET /api/avatar`、`GET /api/casefront/{本地记录ID}`、`GET /api/about`、`POST /api/quit`。

## 版本与发布

- 当前版本写在 `VERSION`，程序内 `main.go` 的 `appVersion` 必须与之保持一致（`version_test.go` 会检查）。
- 每次更新前：提升版本号 → 更新 `VERSION` / `appVersion` / README → 在 `CHANGELOG.md` 增加对应 `## vX.Y.Z - 日期` 段落 → 把 `app.manifest` 的 `assemblyIdentity` 改为 `X.Y.Z.0` 并重新生成 `rsrc_windows_amd64.syso` → 重新编译并生成 `dist/PxPalCollection-vX.Y.Z-win64.zip`。
- 提交并推送后，`.github/workflows/release.yml` 会读取 `VERSION`，从 `CHANGELOG.md` 提取对应版本段落作为 Release 说明，并创建 / 更新 GitHub Release 附件。

## 已验证项（v1.4.8）

- Go 单元测试 / `go vet` 全部通过：AI 配置读写 / API Key 不泄露 / 模拟模型端到端预览与应用、AI 修改范围与字段校验、备份与过期检查；新增 / 修改 / 删除计划、逐字段修改清单（含日期与选项标签）、远端 id 匹配、更新接口回退、推送请求体、拉取计划、IGDB 平台映射与封面地址、统一配置文件读写 / 迁移 / 损坏回退。
- 本地模拟 PxPal 服务的双向同步测试：空本地拉取、再次拉取无增量、修改本地价格后推送预览「修改 1 条」、应用时调用更新接口并回写远端 id、导入导出不携带远端 id。
- 本地模拟 PxPal 删除同步测试：本地删除后排队待同步删除并持久化；推送预览显示「删除 1 条」→ 确认后调用 `DELETE /api/disks/{id}` → 待删除项清除；远端返回 404 也计为删除完成；拉取预览发现 PxPal 已删除的关联记录 → 确认后仅删除该本地记录并保留本地独有记录；等待推送的本地删除不会被拉取复活；其他 PxPal 地址的待删除项不会被误用。
- 前端删除同步交互冒烟测试（jsdom）：已关联记录删除确认框说明「稍后推送预览再次确认」→ 本地删除成功后提示已排队远端删除；推送预览显示红色「删除」标签、删除数量与「仅删除」筛选，确认按钮包含删除数量；拉取预览显示「PxPal 已不存在」的删除项和等待推送提示；两个方向应用后 Toast 均包含删除数量，页面无脚本错误。
- 默认排序测试（jsdom）：以乱序返回 3 条不同购入日期记录和 1 条无购入日期记录，确认默认按购入日期新 → 旧排列、无日期记录排在最后；排序下拉框默认项文案为「默认顺序」。
- 光盘盒渲染开关测试（jsdom）：关闭后平台横幅隐藏、卡盒内边距与背景移除、封面图片仍保留；重新开启恢复卡盒；刷新后读取本地保存的关闭状态，按钮的 `aria-pressed`、提示文字、状态图标与渲染保持一致。
- 启动优化测试：当前数据文件格式且内容未变化时，重新打开不重写文件；本机记录 ID 与 PxPal 映射保持；旧版 v2 数据文件升级到 v3 时保留 ID。Linux 本地服务就绪基准（不含 WebView2 初始化）：106 条约 8.6ms → 5.8ms，10,000 条约 326ms → 76ms。
- 启动加载界面：用无头 Chrome 在延迟接口请求的条件下截图核对浅色 / 深色加载界面（1280×800），确认新图标、标题、进度条、本地数据说明与版本号；普通加载流程下 3 秒后 `#splash` 已从 DOM 移除，主界面正常显示；`splash_test.go` 校验页面、样式、脚本与 Windows 窗口的启动界面接线。WebView2 主窗口「首屏回调前隐藏、3 秒兜底显示」与新版多尺寸图标已随 Windows 版交叉编译通过，未在真实 Windows 桌面环境验证。
- 本地模拟大模型接口测试：AI 配置 → 输入需求 → 生成修改预览（列出价格变化）→ 应用 → 本地记录更新，并验证写入前自动备份。
- 模型配置状态测试：远程服务商填写接口地址和模型但未填 API Key 时不显示「已配置」；清除已保存的 API Key 后状态立即变为「尚未配置」；本地 Ollama、本机或局域网接口不需要 API Key；缺少必需 API Key 时生成预览会被明确拦截。
- 本币价格同步回归测试：模拟 PxPal 返回 `priceCurrency=CNY、localizedPrice=230` 时，拉取预览不再把「本币价格 未填写 → 230」列为修改；外币记录仍正常比较/同步。真实 PxPal 的 106 条 CNY 记录均确认 `localizedPrice` 等于 `purchasePrice`，现在会被忽略/清空；用真实数据拉取预览时，匹配记录更新数为 0，不再出现本币价格假修改。
- 本地模拟联网搜索测试：模型先判断需要联网并生成搜索词 → SearXNG 返回资料 → 最终预览引用搜索结果把发售日期补到购入日期 → 预览显示搜索词 / 来源 / 字段变化 → 应用成功。
- 真实 PxPal 验证：临时新增 1 条测试记录后，用本软件预览显示「修改 1 条」，应用后通过 `PATCH /api/disks/{id}` 成功更新原记录（价格由 1 改为 999）；测试记录已删除，PxPal 恢复 106 条。
- 封面渲染：对照 PxPal 当前 `/api/disks` 的真实 `case-front` 参考图（PS5 / PS4 / Switch / Switch 2）核对卡盒比例、边框、横幅和裁切；关联 PxPal 时改用卡盒图代理 / 缓存，避免重复横幅和封面缩放裁切；`cover_test.go` 验证 `coverUrl` 优先级、带鉴权的 `case-front` 下载与缓存、清除登录态后仍可离线显示缓存、无缓存 / 无登录时回退，以及编辑记录后保留封面元数据；并用无头 Chrome 截图核对网格、详情、关闭卡盒渲染与缓存失效后的 CSS 回退。
- 添加游戏盘：先搜索游戏库再选封面，选中后自动带入名称 / 游戏 ID / 封面 / 平台并保存；直连 IGDB 与通过 PxPal 两种方式可切换；直连 IGDB 的代理测试、空查询提示、配置回填正常。
- 界面：PxPal 风格侧栏 / 主面板、状态与平台筛选、7 列网格（窄屏 4 列）、列表视图、右侧详情检查器（返回 / 编辑 / 删除 / Esc）、同步弹窗与搜索弹窗、空状态、深色主题、PSN 头像同步均验证通过；侧栏底部只保留设置 / 同步 / AI / 光盘盒四个按钮，且整体左对齐；无 console 报错、无失败请求。
- 配置与窗口：窗口大小与 IGDB 设置写入同一 `pxpal-config.json` 且互不覆盖；旧 `pxpal-window.json` 与旧 localStorage 设置可迁移；窗口尺寸逻辑有单元测试。
- 设置界面：无头浏览器（暗色 1280×800）检查「外观 / 数据 / 连接 / AI 与搜索 / 关于」五个页签；主题与光盘盒开关即时生效并写入 localStorage，PxPal / IGDB / AI 表单保存写入 `pxpal-config.json`；关于页显示版本与本地路径；「数据」页提供导入 JSON / 导出 JSON，导出已实际触发下载；AI 修改弹窗和 IGDB 搜索弹窗中的配置表单已移除，改为设置摘要与设置入口；`/api/about` 有 Go 测试，`settings_test.go` 校验设置入口接线。
- IGDB 申请教程：设置页教程按钮打开独立弹窗，关闭后设置界面保持原状态；弹窗显示申请入口、申请步骤、字段填写说明、Redirect URL `https://localhost:8080/callback` 与 Twitch 手机验证说明；教程中的 Twitch / 5SIM 链接通过 `/api/open-url` 在系统默认浏览器打开，接口白名单仅允许 `dev.twitch.tv` 和 `5sim.net`，白名单有 Go 测试。
- **说明**：以上运行测试在 Linux 环境用同一套 Go 源码 + 相同参数编译的 Linux 版完成；Windows exe 由同一源码交叉编译（含图标资源），未在真实 Windows 桌面环境运行验证（WebView2 窗口、启动加载界面的窗口显示时机、资源管理器图标、窗口大小等 Windows 原生行为未实机验证）。
