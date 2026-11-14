import { useCallback } from "react"
import { getRouteApi, useNavigate } from "@tanstack/react-router"
import { DebouncedSearchInput } from "@/components/common/debounced-search-input"
import { PageHeader } from "@/components/common/page-header"
import { PageShell } from "@/components/layout/page-shell"
import { PageTitle } from "@/components/common/page-title"
import { TeacherFilters } from "@/components/teacher/teacher-filters"
import { TeacherList } from "@/components/teacher/teacher-list"
import { PaginationComponent } from "@/components/common/pagination"
import { useTeacherFilters, useTeachers } from "@/hooks/use-teacher"

const TEACHER_SEARCH_DEBOUNCE_MS = 250
const routeApi = getRouteApi("/app/teacher")

export function TeachersPage() {
  const search = routeApi.useSearch()
  const navigate = useNavigate({ from: "/teacher" })
  const page = search.page ?? 1
  const department = search.department ?? ""
  const title = search.title ?? ""
  const q = search.q ?? ""

  const filter = {
    department: department || undefined,
    title: title || undefined,
    q: q || undefined,
    page,
    page_size: 20,
  }
  const { data: filters, isLoading: filtersLoading } = useTeacherFilters()
  const { data, isLoading } = useTeachers(filter)

  const handleSearchChange = useCallback(
    (value: string) => {
      const nextQ = value.trim()
      if (nextQ === q) return

      void navigate({
        search: (prev) => ({
          ...prev,
          q: nextQ || undefined,
          page: 1,
        }),
        replace: true,
        resetScroll: false,
      })
    },
    [navigate, q]
  )

  function handlePageChange(p: number) {
    void navigate({
      search: (prev) => ({ ...prev, page: p }),
      resetScroll: true,
    })
  }

  return (
    <>
      <PageTitle>教师</PageTitle>
      <PageShell>
        <PageHeader
          title="教师"
          description="按姓名、拼音或工号查找教师，查看其开设的课程"
          className="mb-5"
        />

        <DebouncedSearchInput
          placeholder="搜索教师姓名、拼音或工号…"
          value={q}
          debounceMs={TEACHER_SEARCH_DEBOUNCE_MS}
          onDebouncedChange={handleSearchChange}
        />

        <div className="mt-6 flex flex-col gap-8 lg:flex-row">
          {filters && (
            <div className="w-full shrink-0 lg:w-56">
              <TeacherFilters filters={filters} />
            </div>
          )}

          <div className="min-w-0 flex-1 lg:border-l lg:pl-8">
            {data && (
              <p className="mb-3 text-meta text-muted-foreground tabular-nums">
                共 {data.total.toLocaleString("zh-CN")} 位教师
              </p>
            )}

            <TeacherList
              teachers={data?.items ?? []}
              isLoading={isLoading || filtersLoading}
            />

            {data && data.total > 0 && (
              <div className="flex justify-center pt-6">
                <PaginationComponent
                  page={data.page}
                  pageSize={data.page_size}
                  total={data.total}
                  onPageChange={handlePageChange}
                />
              </div>
            )}
          </div>
        </div>
      </PageShell>
    </>
  )
}
