import { useCallback } from "react"
import { getRouteApi, useNavigate } from "@tanstack/react-router"
import { DebouncedSearchInput } from "@/components/common/debounced-search-input"
import { PageHeader } from "@/components/common/page-header"
import { PageShell } from "@/components/layout/page-shell"
import { PageTitle } from "@/components/common/page-title"
import { ReviewList } from "@/components/review/review-list"
import { PaginationComponent } from "@/components/common/pagination"
import { useReviews } from "@/hooks/use-review"

const REVIEW_PAGE_SIZE = 20
const REVIEW_SEARCH_DEBOUNCE_MS = 250
const routeApi = getRouteApi("/app/review")

export function ReviewsPage() {
  const search = routeApi.useSearch()
  const navigate = useNavigate({ from: "/review" })
  const page = Math.max(1, search.page ?? 1)
  const q = (search.q ?? "").trim()
  const { data, isLoading } = useReviews({
    q: q || undefined,
    page,
    page_size: REVIEW_PAGE_SIZE,
  })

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

  function handlePageChange(page: number) {
    void navigate({
      search: (prev) => ({ ...prev, page }),
      resetScroll: true,
    })
  }

  return (
    <>
      <PageTitle>点评</PageTitle>
      <PageShell>
        <PageHeader
          title="点评"
          description="翻翻其他同学写过什么，也可以按关键词找具体课程"
          className="mb-5"
        />

        <DebouncedSearchInput
          placeholder="搜索点评正文…"
          value={q}
          debounceMs={REVIEW_SEARCH_DEBOUNCE_MS}
          onDebouncedChange={handleSearchChange}
        />

        {data && (
          <p className="mt-5 mb-3 text-meta text-muted-foreground tabular-nums">
            共 {data.total.toLocaleString("zh-CN")} 条点评
          </p>
        )}

        <ReviewList
          reviews={data?.items ?? []}
          isLoading={isLoading}
          showCourse
          emptyTitle={q ? `没有找到包含「${q}」的点评` : "这里还没有点评"}
          emptyDescription={
            q ? "换个关键词试试，或者去课程页看看有哪些课" : undefined
          }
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
