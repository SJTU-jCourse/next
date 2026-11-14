import { useState } from "react"
import { getRouteApi, useNavigate } from "@tanstack/react-router"
import { RiFilterLine } from "@remixicon/react"
import { Button } from "@/components/ui/button"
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
import type { TeacherFilters as TeacherFiltersDTO } from "@/api/teacher"

const routeApi = getRouteApi("/app/teacher")

interface TeacherFiltersProps {
  filters: TeacherFiltersDTO
}

export function TeacherFilters({ filters }: TeacherFiltersProps) {
  const search = routeApi.useSearch()
  const navigate = useNavigate({ from: "/teacher" })
  const [mobileOpen, setMobileOpen] = useState(false)
  const hasActiveFilter = Boolean(search.department || search.title)

  function updateFilter(key: "department" | "title", value: string | null) {
    void navigate({
      search: (prev) => ({ ...prev, [key]: value ?? undefined, page: 1 }),
      resetScroll: false,
    })
  }

  const content = (
    <div className="space-y-5">
      <FilterSelect
        label="学院"
        unit="位"
        items={filters.departments}
        selected={search.department ?? null}
        onChange={(v) => updateFilter("department", v)}
      />
      <FilterSelect
        label="职称"
        unit="位"
        items={filters.titles}
        selected={search.title ?? null}
        onChange={(v) => updateFilter("title", v)}
      />
      <ClearFiltersButton
        active={hasActiveFilter}
        onClick={() => {
          void navigate({
            search: { q: search.q, page: 1 },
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
              <SheetTitle>筛选教师</SheetTitle>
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
