import { getRouteApi, Link, useNavigate } from "@tanstack/react-router"
import { PageHeader } from "@/components/common/page-header"
import { PageShell } from "@/components/layout/page-shell"
import { PageTitle } from "@/components/common/page-title"
import { ReviewList } from "@/components/review/review-list"
import { PaginationComponent } from "@/components/common/pagination"
import { Button } from "@/components/ui/button"
import { useAuth } from "@/contexts/auth-context"
import { useUserReviews } from "@/hooks/use-review"

const PAGE_SIZE = 20
const routeApi = getRouteApi("/app/review/mine")

export function UserReviewsPage() {
  const search = routeApi.useSearch()
  const navigate = useNavigate({ from: "/review/mine" })
  const page = Math.max(1, search.page ?? 1)
  const { user, isLoading: authLoading } = useAuth()
  const { data, isLoading } = useUserReviews(user?.id ?? 0, {
    page,
    page_size: PAGE_SIZE,
  })

  function handlePageChange(page: number) {
    void navigate({
      search: (prev) => ({ ...prev, page }),
      resetScroll: false,
    })
  }

  return (
    <>
      <PageTitle>我的点评</PageTitle>
      <PageShell>
        <PageHeader
          title="我的点评"
          description="你发表过的所有课程点评，可以随时修改"
          className="mb-5"
        />

        {!authLoading && !user && (
          <div className="flex flex-col items-center justify-center px-6 py-16 text-center">
            <p className="text-item-title font-medium">登录后查看我的点评</p>
            <p className="mt-1 text-meta text-muted-foreground">
              你的点评只有自己能修改，别人看到的是匿名内容
            </p>
            <Button asChild className="mt-4">
              <Link to="/login">去登录</Link>
            </Button>
          </div>
        )}

        {user && data && (
          <p className="mb-3 text-meta text-muted-foreground tabular-nums">
            共 {data.total} 条点评
          </p>
        )}

        {user && (
          <ReviewList
            reviews={data?.items ?? []}
            isLoading={authLoading || isLoading}
            showCourse
            emptyTitle="你还没有写过点评"
            emptyDescription="找一门上过的课，写点什么吧——几行字也能帮到后面的同学"
          />
        )}

        {user && data && data.total > 0 && (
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
