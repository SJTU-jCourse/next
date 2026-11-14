import { Link } from "@tanstack/react-router"
import { RiAddLine } from "@remixicon/react"
import { Button } from "@/components/ui/button"
import { ReviewCard } from "@/components/review/review-card"
import { ReviewList } from "@/components/review/review-list"
import { PaginationComponent } from "@/components/common/pagination"
import { SectionHeader } from "@/components/common/section-header"
import { CourseReviewFilters } from "./course-review-filters"
import { CourseReviewTrendDialog } from "./course-review-trend-dialog"
import type {
  CourseDetailDTO,
  CourseReviewFilters as CourseReviewFiltersDTO,
} from "@/api/course"
import type { ReviewDTO } from "@/api/review"

type ReviewsPageData = {
  items: ReviewDTO[]
  total: number
  page: number
  page_size: number
}

interface CourseDetailReviewsSectionProps {
  course: CourseDetailDTO
  reviews?: ReviewsPageData
  listedReviews: ReviewDTO[]
  reviewsLoading: boolean
  reviewFilters?: CourseReviewFiltersDTO
  semester?: string
  rating?: number
  orderBy: "created_at" | "updated_at" | "like_count"
  onFilterChange: (next: Record<string, string | undefined>) => void
  onPageChange: (page: number) => void
}

export function CourseDetailReviewsSection({
  course,
  reviews,
  listedReviews,
  reviewsLoading,
  reviewFilters,
  semester,
  rating,
  orderBy,
  onFilterChange,
  onPageChange,
}: CourseDetailReviewsSectionProps) {
  return (
    <section>
      {course.my_review && (
        <div className="mb-8">
          <SectionHeader title="我的点评" className="mb-3" />
          <div className="border-t">
            <ReviewCard review={course.my_review} />
          </div>
        </div>
      )}

      <SectionHeader
        title="课程点评"
        meta={reviews ? `共 ${reviews.total} 条` : undefined}
        actions={
          <div className="flex flex-wrap gap-2">
            <CourseReviewTrendDialog
              courseID={course.id}
              courseName={course.name}
            />
            {!course.my_review && (
              <Button asChild size="sm">
                <Link
                  to="/course/$courseID/review/new"
                  params={{ courseID: String(course.id) }}
                >
                  <RiAddLine data-icon="inline-start" />
                  写点评
                </Link>
              </Button>
            )}
          </div>
        }
        className="mb-4 flex-wrap"
      />

      <div className="mb-4">
        <CourseReviewFilters
          semesters={reviewFilters?.semesters}
          ratings={reviewFilters?.ratings}
          value={{ semester, rating, orderBy }}
          onChange={(next) => {
            const params: Record<string, string | undefined> = {}
            if ("semester" in next) params.semester = next.semester
            if ("rating" in next) {
              params.rating =
                next.rating === undefined ? undefined : String(next.rating)
            }
            if ("orderBy" in next) params.order_by = next.orderBy
            onFilterChange(params)
          }}
        />
      </div>
      <ReviewList
        reviews={listedReviews}
        isLoading={reviewsLoading}
        emptyTitle={course.my_review ? "还没有其他点评" : "这门课还没有点评"}
        emptyDescription={
          course.my_review
            ? "你是第一个分享体验的人"
            : "写一条点评，帮后面的同学了解这门课"
        }
      />

      {reviews && reviews.total > 0 && (
        <div className="flex justify-center pt-4">
          <PaginationComponent
            page={reviews.page}
            pageSize={reviews.page_size}
            total={reviews.total}
            onPageChange={onPageChange}
          />
        </div>
      )}
    </section>
  )
}
