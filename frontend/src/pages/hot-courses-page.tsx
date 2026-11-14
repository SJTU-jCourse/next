import { useState } from "react"
import { PageHeader } from "@/components/common/page-header"
import { PageShell } from "@/components/layout/page-shell"
import { PageTitle } from "@/components/common/page-title"
import { HotCourseList } from "@/components/course/hot-course-list"
import { useHotCourses } from "@/hooks/use-course"
import { Tabs, TabsList, TabsTrigger, TabsContent } from "@/components/ui/tabs"

function formatHotPeriodDescription(
  period: "week" | "month",
  periodKey?: string
) {
  if (!periodKey) return ""
  const [year, value] = periodKey.split("-")
  const number = Number(value)
  if (!year || !Number.isFinite(number)) return ""
  if (period === "week") return `${year} 年第 ${number} 周`
  return `${year} 年第 ${value} 月`
}

export function HotCoursesPage() {
  const [period, setPeriod] = useState<"week" | "month">("week")
  const { data, isLoading } = useHotCourses(period, 50)
  const periodDescription = formatHotPeriodDescription(period, data?.period_key)

  return (
    <>
      <PageTitle>热门</PageTitle>
      <PageShell>
        <PageHeader
          title="热门"
          description="按浏览与点评热度排序，每周一更新"
          className="mb-5"
        />

        <Tabs
          value={period}
          onValueChange={(v) => setPeriod(v as "week" | "month")}
          className="gap-5"
        >
          <div className="flex flex-wrap items-baseline gap-3">
            <TabsList>
              <TabsTrigger value="week">本周</TabsTrigger>
              <TabsTrigger value="month">本月</TabsTrigger>
            </TabsList>
            {periodDescription && (
              <p className="text-meta text-muted-foreground">
                {periodDescription}
              </p>
            )}
          </div>
          <TabsContent value={period}>
            <HotCourseList
              period={period}
              limit={50}
              skeletonCount={10}
              data={data}
              isLoading={isLoading}
              fetchData={false}
            />
          </TabsContent>
        </Tabs>
      </PageShell>
    </>
  )
}
