# 前端视觉规范

本文件是这个仓库 UI 的单一事实来源。改动任何视觉相关的代码前先读它；
新增 token 或组件形态时同步更新它。

配套文档：`CONVENTIONS.md`（代码规范）。

---

## 0. 设计原则

**这是一个文字站，不是评分站。**
FAQ 里写着"数据会骗人，内容才是这个网站存在的核心"。视觉必须服从这个立场：
点评正文是主角，评分只是索引信号。任何时候，一个装饰如果让评分比文字更抢眼，
它就是错的。

由此推导出四条可执行的规则：

1. **一份信息只有一种视觉权重。** 同一层级的元素必须长得一样，跨页面也一样。
2. **颜色只表达含义，不表达装饰。** 没有"第 4 个徽章该用什么颜色"这种问题——
   除非颜色有语义，否则一律中性。
3. **少而准的色相。** 主色青绿 + 评分金 + 三个状态色，就是全部。
4. **结构靠分隔线和留白，不靠卡片。** 信息密集的列表用 `divide-y` 分组，
   不堆圆角卡片。

---

## 1. 色彩

### 1.1 基础色（`src/index.css` 的 `:root` / `.dark`）

| Token | 亮色 | 暗色 | 用途 |
|---|---|---|---|
| `--background` | `oklch(1 0 0)` | `oklch(0.145 0 0)` | 页面底 |
| `--foreground` | `oklch(0.145 0 0)` | `oklch(0.985 0 0)` | 主文字 |
| `--card` | `oklch(1 0 0)` | `oklch(0.19 0 0)` | 卡片/浮层底 |
| `--primary` | `oklch(0.511 0.096 186.391)` | `oklch(0.72 0.1 186.391)` | 品牌青绿：链接、选中态、主按钮 |
| `--primary-foreground` | `oklch(0.984 0.014 180.72)` | `oklch(0.18 0.03 190)` | 主色填充上的文字 |
| `--muted` | `oklch(0.968 0.003 250)` | `oklch(0.23 0 0)` | 最弱底色：表头、标签底 |
| `--accent` | `oklch(0.945 0.004 250)` | `oklch(0.27 0 0)` | 中等底色：hover、分区块 |
| `--secondary` | `oklch(0.932 0.003 250)` | `oklch(0.3 0 0)` | 最实底色：强调徽章 |
| `--muted-foreground` | `oklch(0.52 0.005 250)` | `oklch(0.7 0 0)` | 辅助文字 |
| `--border` | `oklch(0.922 0 0)` | `oklch(1 0 0 / 10%)` | 分隔线、描边 |

**中性三档的顺序是刻意的**：`secondary`（最实）> `accent`（中）> `muted`（最弱）。
旧版这三个 token 曾经是同一个值，导致 hover、选中、禁用视觉上分不出来，
只能到处写 `bg-muted/30` 手调透明度。不要再制造这种局面。

### 1.2 语义色

| Token | 亮色 | 暗色 | 只能用于 |
|---|---|---|---|
| `--rating` | `oklch(0.66 0.145 78)` | `oklch(0.8 0.14 80)` | 星级、评分分布条 |
| `--rating-muted` | `oklch(0.86 0.03 78)` | `oklch(0.4 0.03 80)` | 未点亮的星 |
| `--success` | `oklch(0.5 0.13 155)` | `oklch(0.76 0.15 155)` | 正向数值（积分收入等） |
| `--warning` | `oklch(0.55 0.16 48)` | `oklch(0.8 0.12 70)` | 警告图标、警告描边 |
| `--warning-soft` | `oklch(0.965 0.035 78)` | `oklch(0.28 0.05 70)` | 警告区块底色 |
| `--info` | `oklch(0.52 0.13 250)` | `oklch(0.78 0.11 245)` | 公告、管理员批注 |

对应 Tailwind 类：`text-rating`、`bg-rating`、`text-rating-muted`、`text-success`、
`text-warning`、`bg-warning-soft`、`text-info`。

### 1.3 硬性禁令

- **禁止**在 `src/components/ui/` 以外的任何地方写 Tailwind 调色板类：
  `text-yellow-400`、`bg-emerald-50`、`border-amber-200`、`text-green-600`……
  需要新颜色时，先在 `index.css` 定义语义 token。
- **禁止**用颜色区分并列的中性信息。课程的四类徽章（学分/语言/类别/年级）
  全部是中性色，靠文字区分——它们没有重要性差异，给四种色相会让读者误读。
- **禁止**用同一个色相表达两种含义。旧版 `violet` 同时表示"面向年级"和
  "开课学期"，`amber` 同时表示"热门前三"和"警告"，都是错的。
- **禁止**在没有深色值的情况下加语义 token。两套都要给。

### 1.4 对比度要求（WCAG AA）

| 用途 | 最低对比度 |
|---|---|
| 正文与辅助文字 | 4.5:1 |
| 图标、星级这类图形元素 | 3:1 |

所有现有 token 均已按此校验。改动颜色后必须重新验算——**特别是暗色模式的
`--primary`**：它同时用于文字，旧值 `oklch(0.437 0.078 188.216)` 只有 2.6:1，
在暗色下几乎读不清，这正是本次修正的重点。

验算脚本（改色时跑一次）：

```bash
node -e '
const ok=(L,C,H)=>{const h=H*Math.PI/180,a=C*Math.cos(h),b=C*Math.sin(h);
const l=(L+.3963377774*a+.2158037573*b)**3,m=(L-.1055613458*a-.0638541728*b)**3,
s=(L-.0894841775*a-1.2914855480*b)**3;
return [4.0767416621*l-3.3077115913*m+.2309699292*s,
-1.2684380046*l+2.6097574011*m-.3413193965*s,
-.0041960863*l-.7034186147*m+1.7076147010*s].map(v=>Math.min(1,Math.max(0,v)))};
const lum=([r,g,b])=>.2126*r+.7152*g+.0722*b;
const R=(a,b)=>(Math.max(lum(a),lum(b))+.05)/(Math.min(lum(a),lum(b))+.05);
console.log(R(ok(0.72,0.1,186.391), ok(0.19,0,0)).toFixed(2))  // 改这两个值再跑
'
```

---

## 2. 排版

### 2.1 字号刻度（只有五档）

| Token | 值 | 用途 |
|---|---|---|
| `text-page-title` | 26px / 600 | 每个页面唯一的 `h1` |
| `text-section-title` | 17px / 600 | 页面内区块标题（`h2`） |
| `text-item-title` | 16px / 500 | 列表条目的标题、课程名、教师名 |
| `text-body` | 14px / 400 | 正文、点评内容、长段落 |
| `text-meta` | 13px / 400 | 辅助信息：学院、课程号、时间、计数 |

**不要**手写 `text-2xl font-bold` / `text-lg font-semibold` / `text-base font-medium`。
这三档组合在旧代码里有十几种变体，是"看起来不整齐"的主要来源。

标题的 `letter-spacing` 和 `line-height` 已含在 token 里，不需要另外加
`tracking-tight` 或 `leading-tight`。

### 2.2 字体

- 拉丁：`Noto Sans Variable`（variable，100–900）
- 中文：`Noto Sans SC`，400 / 500 / 600 / 700 各一个字重文件

中文回退顺序在 `@theme` 的 `--font-sans` 里定义。

> 已知的性能问题：4 个 CJK 字重各约 1.1MB，首屏合计 ~4.4MB。若要优化，
> 方向是改用 `@fontsource-variable/noto-sans-sc` 单文件，或对 CJK 做子集化。
> 这不影响一致性，属于独立的性能任务。

### 2.3 中英混排与数字

- 含数字的列（评分、计数、时间、积分）用 `tabular-nums`，保证纵向对齐。
- 课程号、学期号、点评 ID 用 `font-mono`。
- 正文默认 `text-wrap: pretty`，标题 `text-wrap: balance`（已在 base 层设置）。
- 中英文之间不加空格（沿用现有内容风格），但 `jAccount`、`API Key` 内部的
  大小写必须保持一致。

---

## 3. 版面

### 3.1 容器

| Token | 值 | 说明 |
|---|---|---|
| `max-w-page` | 90rem (1440px) | 全站唯一容器宽度。header / main / footer 都用它 |
| `max-w-read` | 68ch | 长文页（关于、FAQ、设置）收窄 |

页面容器一律通过 `PageShell` 使用，**不要**在页面里自己写 `mx-auto max-w-*`。

### 3.2 间距节奏

- 页面级：`PageHeader` 下方 `mb-5` / `mb-6`；区块之间 `space-y-8`。
- 区块内：标题到内容 `mb-3` / `mb-4`。
- 列表条目：统一 `px-3 py-3`（`listItemPadding`），紧凑变体 `px-3 py-2`。
- 两栏布局的间距：`gap-8`，分隔线侧 `pl-8`。

### 3.3 列宽

点评正文**不做**列宽限制，跟随卡片宽度。这是产品决定：内容优先，
让读者自己决定在哪一行停。

---

## 4. 组件形态

### 4.1 分层规则

| 目录 | 规则 |
|---|---|
| `src/components/ui/` | **shadcn 生成物，只读。** 不允许手工修改 |
| `src/components/common/` | 跨业务共享原语：`PageHeader`、`SectionHeader`、`EmptyState`、`ListShell`、`Stars`、`BackLink`、`FilterSelect`、`Pagination` |
| `src/components/<domain>/` | 业务组件，引用 `ui/` 与 `common/` |

**要改 `ui/` 里某个组件的外观，不要动它**——在引用处传 `className` 覆盖。
确实需要全局改变时，改 `ui/` 内部依赖的 CSS 变量（`index.css`），而不是组件本身。

### 4.2 页面骨架

```tsx
<PageShell>
  <PageHeader title="课程" description="……" actions={<Button/>} className="mb-5" />
  {/* 内容 */}
</PageShell>
```

二级页面在 `PageHeader` 之上加 `<BackLink to="/course" label="返回课程列表" />`。

### 4.3 列表

```tsx
<ListShell>
  <CourseCard … />
  <CourseCard … />
</ListShell>
```

- 分隔线由 `ListShell` 统一画（`divide-y` + `border-t`），条目自己**不画** `border-b`。
- 可点击条目用 `listItemInteractiveClasses`（统一 hover `bg-muted/40` +
  `focus-visible:ring-2 ring-ring/50`），不要各写各的。
- 骨架屏必须与真实条目共用 `listItemPadding`，且行数与真实结构一一对应。
  旧代码骨架用 `px-4 py-3`、真实条目用 `p-2`，加载完成时整页跳位。

### 4.4 空状态

```tsx
<EmptyState
  icon={<RiBookOpenLine />}
  title="没有符合条件的课程"
  description="试试放宽筛选条件，或换一个关键词"
  action={<Button …/>}
/>
```

全站唯一种写法。不要再写 `py-12 text-center text-sm text-muted-foreground`。

### 4.5 评分

| 场景 | 组件 |
|---|---|
| 只读（列表、点评、分布图） | `@/components/common/stars` 的 `<Stars>` |
| 可交互（点评表单） | `@/components/review/rating-stars` 的 `<RatingStars>` |

两者共用同一套颜色 token，视觉上应无法区分。

### 4.6 颜色与状态对应

| 状态 | 表现 |
|---|---|
| 选中（导航、Tab） | `text-primary` / `bg-primary/10` |
| hover | `bg-muted/40`（列表）、`bg-accent`（菜单项） |
| 禁用 | `opacity-50` + `pointer-events-none` |
| 主操作 | `Button` 默认变体（实心主色） |
| 次操作 | `variant="outline"` |
| 辅助操作 | `variant="ghost"` + `text-muted-foreground` |

点评卡片里的操作按钮（分享/编辑/管理）默认 `opacity-60`，`group-hover` 时
才完全不透明——它们是次要动作，不该和点赞抢注意力。

---

## 5. 文案

### 5.1 人称

全站统一用**"你"**，不用"您"。旧版 about 页全用"您"、FAQ 页混用，已统一。

### 5.2 术语表

| 概念 | 固定用词 | 不要用 |
|---|---|---|
| 用户写的课程评价 | 点评 | 评价、评论 |
| 授课人 | 教师 | 老师（在 UI 标签和标题里） |
| 进入系统 | 登录 | 登陆 |
| 用户标识 | 账号 | 帐号 |
| 标记课程 | 关注 | 收藏 |
| 选课数据 | 选课记录 | 我的课程（作为条目名称时） |

### 5.3 空状态

`title` 说清"现在没有什么"，`description` 说"可以做什么"或"为什么"。
**不要**写"暂无数据"。

- ✅ `title="还没有关注任何课程"` / `description="在课程页把关心的课标为「关注」，它们会出现在这里"`
- ❌ `title="暂无数据"`

### 5.4 按钮

用动词短语，说清点击后发生什么：`写点评`、`同步课表`、`清除筛选`、`去登录`。
不用 `提交`、`确定` 这类不知道会发生什么万能词。

### 5.5 标点

- 中文文案用全角标点。
- 省略号用 `…`（不是 `...`）。
- 完整句子带句号，短标签不带。

---

## 6. 可访问性

- 所有仅图标按钮必须有 `aria-label`。
- 当前页导航项加 `aria-current="page"`。
- 装饰性图标加 `aria-hidden="true"`。
- 星级用 `role="img"` + `aria-label` 说明数值，而不是让屏幕阅读器读五个图标。
- 焦点态统一 `focus-visible:ring-2 ring-ring/50`，不要用 `:focus`。
- 动画遵循 `prefers-reduced-motion`（已有全局降级规则）。
- 移动端点击目标不小于 32×32（`size-8`）。

---

## 7. 暗色模式

- 两套 token 必须同时定义，不允许只做亮色。
- 暗色下不要用"把亮色值调暗"的思路，要重新挑对比度达标的色值。
- 暗色 `--primary` 是**文字色**，必须 ≥4.5:1（当前 7.8:1 on card）。
- 验证方式：`pnpm dev` 后在设置页切到暗色，逐页检查。

---

## 8. 响应式

| 断点 | 布局 |
|---|---|
| `<768px` | 单栏；导航收进 Sheet；筛选收进 Sheet |
| `768–1024px` | 单栏，但侧栏内容移到下方 |
| `≥1024px` | 两栏；筛选侧栏 `lg:w-56` + `lg:border-l lg:pl-8` |

容器在 `≥1920px` 时水平居中，两侧留白。已验证 375 / 768 / 1024 / 1440 /
1920 / 2560 / 3440 七个宽度。

---

## 9. 改动检查清单

提交 UI 改动前逐条确认：

- [ ] 没有新增 Tailwind 调色板硬编码（`grep -rE "(text|bg|border)-(yellow|green|emerald|sky|amber|violet|blue|red)-[0-9]" src --include=*.tsx | grep -v components/ui`）
- [ ] 字号只用了五个 token 之一，没有 `text-2xl font-bold` 这类手写组合
- [ ] 页面用了 `PageShell` + `PageHeader`，没有自写容器
- [ ] 列表用了 `ListShell`，条目没有自画 `border-b`
- [ ] 空状态用了 `EmptyState`
- [ ] 骨架屏 padding 与真实条目一致
- [ ] 暗色模式看过一遍
- [ ] 移动端（375px）看过一遍
- [ ] 没有修改 `src/components/ui/` 下的文件
- [ ] 新文案符合第 5 节的术语和语气
