# 前端代码规范

配套文档：`DESIGN.md`（视觉规范）。**视觉相关的规则不在本文件重复**，
凡涉及颜色、字号、间距、组件形态，以 `DESIGN.md` 为准。

---

## 1. 技术栈（不要替换）

| 类别 | 选型 |
|---|---|
| 构建 | Vite 8 |
| 框架 | React 19 + TypeScript strict |
| 路由 | TanStack Router（文件无关，集中在 `src/router.tsx`） |
| 服务端状态 | TanStack Query v5（**唯一的**服务端状态来源） |
| 表单 | TanStack Form |
| 样式 | Tailwind v4（CSS-first，无 `tailwind.config.js`） |
| 组件 | shadcn/Radix（`src/components/ui/`） |
| 图标 | `@remixicon/react` |
| 图表 | Recharts |
| Lint / Format | oxlint / oxfmt |
| 测试 | Vitest |

新增依赖前先确认现有依赖能解决。引入新的 UI 库、CSS-in-JS、状态管理库需要
先说清楚为什么现有方案不够。

---

## 2. 目录与分层

```
src/
  api/          每域一个模块；client.ts 是唯一 HTTP 入口
  hooks/        TanStack Query 封装，一域一文件
  pages/        路由组件，kebab-case 文件名
  components/
    ui/         shadcn 生成物，只读
    common/     跨业务共享原语
    <domain>/   业务组件（course/ review/ teacher/ auth/ …）
  contexts/     React context（auth、theme）
  lib/          纯函数工具
  config/       品牌、认证配置
  mocks/        MSW handlers（VITE_ENABLE_MOCKS=true 才启用）
```

依赖方向单向：`pages → components/<domain> → components/common → components/ui`。
`components/common` **不允许** import 任何 `components/<domain>` 的东西。

---

## 3. `components/ui/` 是只读的

这是硬规则。

- 不允许手工修改 `src/components/ui/*.tsx` 里的 className、variant、结构。
- 需要不同外观时，**在引用处传 `className` 覆盖**：

  ```tsx
  // ✅ 业务层扩展
  <Button variant="ghost" size="sm" className="text-muted-foreground">
    反馈信息有误
  </Button>

  // ❌ 改 ui/button.tsx 的 ghost 变体
  ```

- 需要全局变更时，改 CSS 变量（`src/index.css`），不要改组件。
- 用 `npx shadcn@latest add <component>` 新增组件时，生成后即视为只读。

> 历史原因：`tabs.tsx`、`input.tsx`、`checkbox.tsx` 里有一些非 shadcn 默认的
> 定制（`animate-tab-pop`、`focus-visible:-translate-y-px`）。这些是既有状态，
> 不要在此基础上继续加。新需求请在调用处扩展。

---

## 4. 数据层

### 4.1 API 模块

```ts
// src/api/course.ts
export function getCourses(filter: CourseListFilter) {
  return apiClient<CourseListResponse>(`/course?${buildQuery(filter)}`)
}
```

- `apiClient<T>()` 已经处理 cookie、CSRF、`HttpError`，不要绕过它直接用 `fetch`。
- 一个域一个文件，导出命名函数，不导出 class。

### 4.2 Hooks

```ts
// src/hooks/use-course.ts
export function useCourses(filter: CourseListFilter) {
  return useQuery({
    queryKey: courseKeys.list(filter),
    queryFn: () => getCourses(filter),
  })
}
```

- query key 用 `xxxKeys` 工厂函数集中管理，不要散落字符串数组。
- 变更后用 `invalidateQueries` 精确失效，不要 `invalidateQueries()` 全清。
- 需要乐观更新的场景（点赞）参考 `useVoteReview`，包含回滚。
- **组件里不写 `useEffect` + `fetch`**。所有远程数据走 Query。

### 4.3 路由

- 所有路由集中在 `src/router.tsx`，search 参数校验在 `src/router-search.ts`。
- 页面组件通过 `getRouteApi("/app/xxx")` 拿 params/search，不要用 `useParams` 裸取。
- 筛选态存在 URL 里，不要放 `useState`——要能分享链接、能前进后退。
- 需要登录的路由挂 `requireAuth`，不要在页面里判断后 `navigate`。

---

## 5. 组件写法

### 5.1 基本约定

- 函数组件 + 具名导出（`export function Xxx()`），不用 default export。
- 组件名 PascalCase，文件名 kebab-case。
- 页面文件名以 `-page.tsx` 结尾。
- Props 用 `interface XxxProps`，紧贴组件定义上方。
- 不写 `React.FC`，不用 `forwardRef`（React 19 已不需要）。
- 条件 className 用 `cn()`，不用模板字符串拼接。

### 5.2 必须优先使用共享原语

写新页面前先确认这些已存在的组件能否直接用：

| 场景 | 用这个 |
|---|---|
| 页面标题 + 描述 + 操作 | `PageHeader` |
| 区块标题 + 计数 + 操作 | `SectionHeader` |
| "查看更多" | `SectionMoreLink` |
| 空状态 | `EmptyState` |
| 列表容器 | `ListShell` |
| 列表条目 padding | `listItemPadding` / `listItemPaddingDense` |
| 条目 hover/focus | `listItemInteractiveClasses` |
| 只读星级 | `Stars` |
| 返回入口 | `BackLink` |
| 侧栏筛选下拉 | `FilterSelect` + `ClearFiltersButton` |
| 分页 | `PaginationComponent` |
| 页面容器 | `PageShell` |

**发现两个地方在做同一件事，就抽到 `common/`。**
`FilterSelect` 就是这么来的——课程筛选和教师筛选原本各有一份 150 行的重复实现。

### 5.3 骨架屏

骨架屏必须：

1. 与真实条目共用同一个 padding 常量；
2. 行数、行高与真实结构一一对应；
3. 用 `<Skeleton>` 原语，不要自绘 `animate-pulse` div。

```tsx
export function CourseCardSkeleton() {
  return (
    <div className={listItemPadding}>   {/* ← 和 CourseCard 同一个常量 */}
      <div className="flex items-start gap-4">
        <div className="min-w-0 flex-1 space-y-1.5">
          <Skeleton className="h-3 w-14" />
          <Skeleton className="h-4 w-3/5" />
          {/* 行数与真实卡片一致 */}
        </div>
        <RatingDisplaySkeleton />
      </div>
    </div>
  )
}
```

### 5.4 列表 `key`

用稳定的业务 ID（`course.id`、`review.id`）。不要用数组下标，
除非该列表是纯静态的骨架占位。

---

## 6. 样式

- Tailwind 类名顺序交给 `oxfmt` 统一，不要手工排序。
- 条件类名一律 `cn()`。
- 不使用内联 `style`，除非是动态计算值（如进度条 `width: ${pct}%`）。
- **不新增** `tailwind.config.js`。token 定义在 `src/index.css` 的 `@theme` 里。
- 新增工具类前先检查是否已有 token 可用（见 `DESIGN.md` 第 2 节）。
- 负数 / 任意值语法（`mt-[-3px]`、`w-[calc(...)]`）尽量少用；确需使用请加注释说明原因。

### 禁止清单

```bash
# 这些在 code review 里会被要求改：
text-yellow-400  bg-emerald-50  border-amber-200  text-green-600   # 硬编码调色板
text-2xl font-bold  text-lg font-semibold  text-base font-medium   # 手写字号组合
mx-auto max-w-7xl / max-w-360                                       # 自写容器
py-12 text-center text-sm text-muted-foreground                     # 自写空状态
hover:bg-muted/30  vs  hover:bg-muted/40                            # 不一致的 hover
focus:ring-2 （用 focus-visible）                                    # 错误的焦点选择器
```

---

## 7. TypeScript

- `strict` 已开启，不要用 `any`。确需时用 `unknown` + 收窄。
- 类型从 `src/api/` 的 DTO 导出，组件里不重复定义同构类型。
- 不用 `as` 断言绕过类型；确实需要时旁边写注释说明为什么安全。
- 不用 `@ts-ignore`；必要时用 `@ts-expect-error` 并写明原因。

---

## 8. 可访问性

见 `DESIGN.md` 第 6 节。代码层面的硬要求：

- 仅图标按钮必须 `aria-label`。
- 点击区域用 `<button>` 或 `<a>`，不挂 `onClick` 到 `<div>`。
- 表单控件必须有 `<Label htmlFor>` 或 `aria-label`。
- 自定义交互组件要支持键盘（Tab 可达、Enter/Space 触发）。

---

## 9. 测试

- `pnpm test`（Vitest）。
- 优先为纯函数写测试（`lib/`、`review-form-template.ts`），
  不要为展示型组件写快照测试。
- 涉及表单校验、模板解析这类逻辑的改动必须带测试。

---

## 10. 命令

```bash
pnpm dev        # :5173，代理 /api → course.sjtu.plus
pnpm typecheck  # tsc -b --noEmit
pnpm lint       # oxlint
pnpm format     # oxfmt --write
pnpm test       # vitest run
pnpm build      # tsc -b && vite build
```

**提交前至少跑 `pnpm typecheck` 和 `pnpm lint`。**

> 注意：本仓库的 `tsc` 在 `node_modules/.bin/` 下，`npx tsc` 会因 pnpm 的
> 目录布局解析失败，用 `./node_modules/.bin/tsc -b --noEmit`。

### 本地对接线上数据

`vite.config.ts` 已把 `/api` 代理到 `https://course.sjtu.plus`。接口需要登录，
直接在浏览器里登录一次即可，登录态由 cookie 维持。

MSW mock 是**选择性启用**的：`VITE_ENABLE_MOCKS=true pnpm dev`。

---

## 11. Git

- 提交信息短祈使句，带类型前缀：`feat:` / `fix:` / `refine` / `style` / `docs:`。
- 一次提交只做一件事。重构与功能改动分开。
- 改 UI 时如果同时调整了文案，分成两个提交更好读。

---

## 12. 新增 UI 的流程

1. 读 `DESIGN.md`，确认要用哪些 token 和原语。
2. 先检查 `components/common/` 有没有能复用的。
3. 需要新原语时，先加到 `common/`，再在业务里用——不要先写在页面里等着以后抽。
4. 实现后对照 `DESIGN.md` 第 9 节的检查清单过一遍。
5. 暗色模式 + 375px 宽度各看一次。
6. 如果引入了新 token 或新原语，**同步更新 `DESIGN.md`**。
