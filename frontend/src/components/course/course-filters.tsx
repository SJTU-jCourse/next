import { useState } from "react"
import { getRouteApi, useNavigate } from "@tanstack/react-router"
import { RiFilterLine } from "@remixicon/react"
import { Button } from "@/components/ui/button"
import { Tabs, TabsList, TabsTrigger } from "@/components/ui/tabs"
import { Label } from "@/components/ui/label"
import {
  Sheet,
  SheetContent,
  SheetHeader,
  SheetTitle,
  SheetTrigger,
} from "@/components/ui/sheet"
import { ScrollArea } from "@/components/ui/scroll-area"
import {
  ClearFiltersButton,
  FilterSelect,
} from "@/components/common/filter-select"
import { FILTER_ALL } from "@/components/common/filter-constants"
import type { CourseFilters as CourseFiltersDTO } from "@/api/course"

const routeApi = getRouteApi("/app/course")
type CourseSearch = ReturnType<typeof routeApi.useSearch>
type FilterKey = keyof Pick<
  CourseSearch,
  | "categories"
  | "credit"
  | "department"
  | "language"
  | "order_by"
  | "target_years"
>

interface CourseFiltersProps {
  filters: CourseFiltersDTO
}

export function CourseFilters({ filters }: CourseFiltersProps) {
  const search = routeApi.useSearch()
  const navigate = useNavigate({ from: "/course" })
  const [mobileOpen, setMobileOpen] = useState(false)
  const orderBy = search.order_by ?? "rating_score"
  const hasActiveFilter = Boolean(
    search.department ||
    search.language ||
    search.categories?.length ||
    search.target_years?.length ||
    search.credit !== undefined ||
    search.order_by
  )

  function updateFilter(key: FilterKey, value: string | string[] | null) {
    let nextValue: string | string[] | number | undefined
    if (value === null || value === "" || value === FILTER_ALL) {
      nextValue = undefined
    } else if (Array.isArray(value)) {
      nextValue = value.length === 0 ? undefined : value
    } else if (key === "categories" || key === "target_years") {
      nextValue = [value]
    } else if (key === "credit") {
      const credit = Number(value)
      nextValue = Number.isFinite(credit) ? credit : undefined
    } else {
      nextValue = value
    }

    void navigate({
      search: (prev) => ({ ...prev, [key]: nextValue, page: 1 }),
      resetScroll: false,
    })
  }

  const content = (
    <div className="space-y-5">
      <div className="space-y-2">
        <Label className="text-meta text-muted-foreground">排序</Label>
        <Tabs
          value={orderBy}
          onValueChange={(v) => updateFilter("order_by", v)}
        >
          <TabsList className="w-full">
            <TabsTrigger value="rating_score" className="flex-1">
              综合评分
            </TabsTrigger>
            <TabsTrigger value="rating_count" className="flex-1">
              点评数量
            </TabsTrigger>
          </TabsList>
        </Tabs>
      </div>

      <FilterSelect
        label="课程类别"
        items={filters.categories}
        selected={search.categories?.[0] ?? null}
        onChange={(v) => updateFilter("categories", v)}
      />
      <FilterSelect
        label="学分"
        unit="门"
        items={filters.credits}
        selected={search.credit === undefined ? null : String(search.credit)}
        onChange={(v) => updateFilter("credit", v)}
      />
      <FilterSelect
        label="授课语言"
        items={filters.languages}
        selected={search.language ?? null}
        onChange={(v) => updateFilter("language", v)}
      />
      <FilterSelect
        label="目标年级"
        items={filters.target_years}
        selected={search.target_years?.[0] ?? null}
        onChange={(v) => updateFilter("target_years", v)}
      />
      <FilterSelect
        label="开课单位"
        items={filters.departments}
        selected={search.department ?? null}
        onChange={(v) => updateFilter("department", v)}
      />

      <ClearFiltersButton
        active={hasActiveFilter}
        onClick={() => {
          void navigate({
            search: {
              q: search.q,
              page: 1,
            },
            resetScroll: false,
          })
        }}
      />
    </div>
  )

  return (
    <>
      <aside className="hidden lg:block">{content}</aside>
      <div className="lg:hidden">
        <Sheet open={mobileOpen} onOpenChange={setMobileOpen}>
          <SheetTrigger asChild>
            <Button variant="outline" size="sm">
              <RiFilterLine data-icon="inline-start" />
              筛选
            </Button>
          </SheetTrigger>
          <SheetContent side="left" className="w-72">
            <SheetHeader>
              <SheetTitle>筛选课程</SheetTitle>
            </SheetHeader>
            <ScrollArea className="mt-4 h-[calc(100vh-6rem)] px-4">
              {content}
            </ScrollArea>
          </SheetContent>
        </Sheet>
      </div>
    </>
  )
}
