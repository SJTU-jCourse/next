import { getRouteApi, useNavigate } from "@tanstack/react-router"
import { PageHeader } from "@/components/common/page-header"
import { PageShell } from "@/components/layout/page-shell"
import { PageTitle } from "@/components/common/page-title"
import { ReviewList } from "@/components/review/review-list"
import { PaginationComponent } from "@/components/common/pagination"
import { useFollowedReviews } from "@/hooks/use-review"

const routeApi = getRouteApi("/app/review/followed")

export function FollowedReviewsPage() {
  const search = routeApi.useSearch()
  const navigate = useNavigate({ from: "/review/followed" })
  const page = search.page ?? 1
  const { data, isLoading } = useFollowedReviews({ page, page_size: 20 })

  function handlePageChange(page: number) {
    void navigate({
      search: (prev) => ({ ...prev, page }),
      resetScroll: false,
    })
  }

  return (
    <>
      <PageTitle>关注动态</PageTitle>
      <PageShell>
        <PageHeader
          title="关注动态"
          description="你标为「关注」的课程，新点评会出现在这里"
          className="mb-5"
        />

        {data && (
          <p className="mb-3 text-meta text-muted-foreground tabular-nums">
            共 {data.total} 条点评
          </p>
        )}

        <ReviewList
          reviews={data?.items ?? []}
          isLoading={isLoading}
          showCourse
          emptyTitle="关注的课程还没有新点评"
          emptyDescription="在课程页把关心的课标为「关注」，有新点评时会出现在这里"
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
      </PageShell>
    </>
  )
}
