import { ReviewCard } from "./review-card"
import { ReviewCardSkeleton } from "./review-card-skeleton"
import { EmptyState } from "@/components/common/empty-state"
import { ListShell } from "@/components/common/list-shell"
import { RiChatQuoteLine } from "@remixicon/react"
import type { ReviewDTO } from "@/api/review"

interface ReviewListProps {
  reviews: ReviewDTO[]
  isLoading?: boolean
  showCourse?: boolean
  emptyTitle?: string
  emptyDescription?: string
  skeletonCount?: number
}

export function ReviewList({
  reviews,
  isLoading,
  showCourse,
  emptyTitle = "这里还没有点评",
  emptyDescription = "成为第一个分享这门课体验的人",
  skeletonCount = 4,
}: ReviewListProps) {
  if (isLoading) {
    return (
      <ListShell>
        {Array.from({ length: skeletonCount }).map((_, i) => (
          <ReviewCardSkeleton key={i} showCourse={showCourse} />
        ))}
      </ListShell>
    )
  }

  if (reviews.length === 0) {
    return (
      <EmptyState
        icon={<RiChatQuoteLine />}
        title={emptyTitle}
        description={emptyDescription}
      />
    )
  }

  return (
    <ListShell>
      {reviews.map((review) => (
        <ReviewCard key={review.id} review={review} showCourse={showCourse} />
      ))}
    </ListShell>
  )
}
