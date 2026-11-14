import { getRouteApi, useNavigate } from "@tanstack/react-router"
import { RiBookOpenLine } from "@remixicon/react"
import { TitleBadge } from "@/components/ui/title-badge"
import { Skeleton } from "@/components/ui/skeleton"
import { Tabs, TabsList, TabsTrigger } from "@/components/ui/tabs"
import { CourseCard, CourseCardSkeleton } from "@/components/course/course-card"
import { PaginationComponent } from "@/components/common/pagination"
import { BackLink } from "@/components/common/back-link"
import { EmptyState } from "@/components/common/empty-state"
import { ListShell } from "@/components/common/list-shell"
import { SectionHeader } from "@/components/common/section-header"
import { PageShell } from "@/components/layout/page-shell"
import { PageTitle } from "@/components/common/page-title"
import { displayTeacherTitle } from "@/lib/utils"
import { useTeacher, useTeacherCourses } from "@/hooks/use-teacher"

type CourseSort = "rating_score" | "rating_count"
const routeApi = getRouteApi("/app/teacher/$teacherID")

export function TeacherDetailPage() {
  const { teacherID } = routeApi.useParams()
  const id = Number(teacherID)
  const search = routeApi.useSearch()
  const navigate = useNavigate({ from: "/teacher/$teacherID" })
  const page = search.page ?? 1
  const orderByParam = search.order_by
  const orderBy: CourseSort | undefined =
    orderByParam === "rating_score" || orderByParam === "rating_count"
      ? orderByParam
      : undefined
  const selectedOrderBy = orderBy ?? "rating_score"
  const { data: teacher, isLoading: isTeacherLoading } = useTeacher(id)
  const { data, isLoading } = useTeacherCourses(id, {
    order_by: orderBy,
    page,
    page_size: 20,
  })
  const teacherTitle = displayTeacherTitle(teacher?.title)

  function updateCourseSort(value: string) {
    const nextOrderBy: CourseSort | undefined =
      value === "rating_count" ? "rating_count" : undefined
    void navigate({
      search: (prev) => ({ ...prev, order_by: nextOrderBy, page: 1 }),
      resetScroll: false,
    })
  }

  function handlePageChange(p: number) {
    void navigate({
      search: (prev) => ({ ...prev, page: p }),
      resetScroll: false,
    })
  }

  return (
    <>
      <PageTitle>{teacher?.name ?? "教师"}</PageTitle>
      <PageShell>
        <BackLink to="/teacher" label="返回教师列表" />

        <div className="space-y-8">
          <header className="space-y-2">
            {isTeacherLoading ? (
              <div className="space-y-2">
                <Skeleton className="h-7 w-40" />
                <Skeleton className="h-4 w-56" />
              </div>
            ) : teacher ? (
              <>
                <div className="flex flex-wrap items-baseline gap-x-2 gap-y-1">
                  <h1 className="text-page-title">{teacher.name}</h1>
                  {teacherTitle && <TitleBadge>{teacherTitle}</TitleBadge>}
                </div>
                <p className="flex flex-wrap items-center gap-2 text-meta text-muted-foreground">
                  <span className="font-mono tabular-nums">{teacher.code}</span>
                  {teacher.department && (
                    <>
                      <span aria-hidden="true">·</span>
                      <span>{teacher.department}</span>
                    </>
                  )}
                </p>
              </>
            ) : (
              <>
                <h1 className="text-page-title">这位教师还没有记录</h1>
                <p className="text-meta text-muted-foreground">
                  工号 {id} 可能已经变更或被合并到其他教师条目
                </p>
              </>
            )}
          </header>

          <section>
            <SectionHeader
              title="开设课程"
              meta={data ? `共 ${data.total} 门` : undefined}
              actions={
                <Tabs value={selectedOrderBy} onValueChange={updateCourseSort}>
                  <TabsList>
                    <TabsTrigger value="rating_score">综合评分</TabsTrigger>
                    <TabsTrigger value="rating_count">点评数量</TabsTrigger>
                  </TabsList>
                </Tabs>
              }
              className="mb-4 flex-wrap"
            />

            {isLoading ? (
              <ListShell>
                {Array.from({ length: 3 }).map((_, i) => (
                  <CourseCardSkeleton key={i} />
                ))}
              </ListShell>
            ) : data && data.items.length > 0 ? (
              <>
                <ListShell>
                  {data.items.map((course) => (
                    <CourseCard key={course.id} course={course} />
                  ))}
                </ListShell>
                <div className="flex justify-center pt-6">
                  <PaginationComponent
                    page={data.page}
                    pageSize={data.page_size}
                    total={data.total}
                    onPageChange={handlePageChange}
                  />
                </div>
              </>
            ) : (
              <EmptyState
                icon={<RiBookOpenLine />}
                title="暂无开设课程"
                description="这位教师当前学期没有可查的课程记录"
              />
            )}
          </section>
        </div>
      </PageShell>
    </>
  )
}
