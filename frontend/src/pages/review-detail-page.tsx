import { getRouteApi, useNavigate, useRouter } from "@tanstack/react-router"
import { Skeleton } from "@/components/ui/skeleton"
import { ReviewCard } from "@/components/review/review-card"
import { BackLink } from "@/components/common/back-link"
import { EmptyState } from "@/components/common/empty-state"
import { PageShell } from "@/components/layout/page-shell"
import { PageTitle } from "@/components/common/page-title"
import { useReview } from "@/hooks/use-review"

const routeApi = getRouteApi("/app/review/$reviewID")

/**
 * 点评详情页。
 *
 * 单条点评在宽屏上不适合铺满：阅读宽度收窄到 `max-w-read`，
 * 这样长点评读起来像一篇文章，而不是一块被裁切的表格行。
 */
export function ReviewDetailPage() {
  const navigate = useNavigate()
  const router = useRouter()
  const { reviewID } = routeApi.useParams()
  const id = Number(reviewID)
  const { data: review, isLoading } = useReview(id)

  function handleBack() {
    if (router.history.canGoBack()) {
      router.history.back()
      return
    }

    void navigate({ to: "/review" })
  }

  if (isLoading) {
    return (
      <>
        <PageTitle>点评</PageTitle>
        <PageShell>
          <BackLink label="返回" onClick={handleBack} />
          <div className="space-y-3">
            <Skeleton className="h-4 w-40" />
            <Skeleton className="h-4 w-full" />
            <Skeleton className="h-4 w-11/12" />
            <Skeleton className="h-4 w-3/4" />
          </div>
        </PageShell>
      </>
    )
  }

  if (!review) {
    return (
      <>
        <PageTitle>点评</PageTitle>
        <PageShell>
          <BackLink label="返回" onClick={handleBack} />
          <EmptyState
            title="这条点评不存在"
            description="它可能已被作者删除，或者链接里的编号有误"
          />
        </PageShell>
      </>
    )
  }

  return (
    <>
      <PageTitle>点评</PageTitle>
      <PageShell>
        <BackLink label="返回" onClick={handleBack} />
        <div className="max-w-read border-t">
          <ReviewCard review={review} showCourse showVoteButtons />
        </div>
      </PageShell>
    </>
  )
}
