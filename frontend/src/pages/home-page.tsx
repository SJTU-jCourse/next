import { Link } from "@tanstack/react-router"
import { PageShell } from "@/components/layout/page-shell"
import { PageTitle } from "@/components/common/page-title"
import {
  SectionHeader,
  SectionMoreLink,
} from "@/components/common/section-header"
import { ReviewList } from "@/components/review/review-list"
import { HotCourseList } from "@/components/course/hot-course-list"
import { FollowedCourseList } from "@/components/course/followed-course-list"
import { useReviews } from "@/hooks/use-review"

/**
 * 首页。
 *
 * 布局意图：左栏是站点的核心资产（最新点评），右栏是索引信息（热门、关注）。
 * 两栏用一条分隔线划开而不是两张卡片——这是一个"看内容"的页面，
 * 卡片边框会把它拆成仪表盘。
 */
export function HomePage() {
  const { data: reviewsData, isLoading: reviewsLoading } = useReviews({
    page: 1,
    page_size: 20,
  })

  return (
    <>
      <PageTitle />
      <PageShell>
        <div className="lg:flex lg:gap-8">
          <section className="min-w-0 flex-1">
            <SectionHeader
              title="最新点评"
              actions={<SectionMoreLink to="/review" />}
              className="mb-3"
            />
            <ReviewList
              reviews={reviewsData?.items ?? []}
              isLoading={reviewsLoading}
              showCourse
            />
          </section>

          <div className="mt-8 w-full shrink-0 space-y-8 lg:mt-0 lg:w-80 lg:border-l lg:pl-8 xl:w-96">
            <section>
              <SectionHeader
                title="热门课程"
                meta="本周"
                actions={<SectionMoreLink to="/course/hot" />}
                className="mb-3"
              />
              <HotCourseList period="week" limit={10} skeletonCount={10} />
            </section>

            <section>
              <SectionHeader
                title="已关注课程"
                actions={
                  <Link
                    to="/course/mine"
                    search={{ type: "followed" }}
                    className="text-meta text-muted-foreground transition-colors hover:text-foreground"
                  >
                    查看更多
                  </Link>
                }
                className="mb-3"
              />
              <FollowedCourseList limit={10} skeletonCount={10} />
            </section>
          </div>
        </div>
      </PageShell>
    </>
  )
}
