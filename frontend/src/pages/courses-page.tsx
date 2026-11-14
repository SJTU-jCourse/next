import { getRouteApi, useNavigate } from "@tanstack/react-router"
import { CourseSearchBar } from "@/components/course/course-search-bar"
import { CourseList } from "@/components/course/course-list"
import { CourseFilters } from "@/components/course/course-filters"
import { PaginationComponent } from "@/components/common/pagination"
import { PageHeader } from "@/components/common/page-header"
import { PageShell } from "@/components/layout/page-shell"
import { PageTitle } from "@/components/common/page-title"
import { useCourseFilters, useCourses } from "@/hooks/use-course"
import type { CourseListFilter } from "@/api/course"

const routeApi = getRouteApi("/app/course")

export function CoursesPage() {
  const search = routeApi.useSearch()
  const navigate = useNavigate({ from: "/course" })

  function toFilter() {
    return {
      q: search.q,
      department: search.department,
      language: search.language,
      categories: search.categories,
      target_years: search.target_years,
      credit: search.credit,
      order_by: search.order_by as CourseListFilter["order_by"] | undefined,
      page: search.page,
      page_size: 20,
    }
  }

  const filter = toFilter()
  const { data: filters } = useCourseFilters()
  const { data, isLoading } = useCourses(filter)

  function handlePageChange(page: number) {
    void navigate({
      search: (prev) => ({ ...prev, page }),
      resetScroll: true,
    })
  }

  return (
    <>
      <PageTitle>课程</PageTitle>
      <PageShell>
        <PageHeader
          title="课程"
          description="搜索课程名、课程号或教师名，查看历史点评与评分"
          className="mb-5"
        />

        <CourseSearchBar />

        <div className="mt-6 flex flex-col gap-8 lg:flex-row">
          {filters && (
            <div className="w-full shrink-0 lg:w-56">
              <CourseFilters filters={filters} />
            </div>
          )}

          <div className="min-w-0 flex-1 lg:border-l lg:pl-8">
            {data && (
              <p className="mb-3 text-meta text-muted-foreground tabular-nums">
                共 {data.total.toLocaleString("zh-CN")} 门课程
              </p>
            )}

            <CourseList courses={data?.items ?? []} isLoading={isLoading} />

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
