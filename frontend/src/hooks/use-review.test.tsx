import { QueryClient, QueryClientProvider } from "@tanstack/react-query"
import { renderToStaticMarkup } from "react-dom/server"
import { describe, expect, it, vi } from "vitest"
import { createReview, deleteReview, updateReview } from "@/api/review"
import {
  useCreateReview,
  useDeleteReview,
  useUpdateReview,
  useUpdateReviewModeratorRemark,
} from "./use-review"

vi.mock("@/api/review", () => ({
  createReview: vi.fn(),
  updateReview: vi.fn(),
  deleteReview: vi.fn(),
  updateReviewModeratorRemark: vi.fn(),
}))

const target = { reviewID: 17, courseID: 42 }
const cmd = { rating: 4, semester: "2025-2026-1", content: "课程内容充实" }

function useWrites() {
  return {
    create: useCreateReview().mutateAsync,
    edit: useUpdateReview().mutateAsync,
    remove: useDeleteReview().mutateAsync,
    remark: useUpdateReviewModeratorRemark().mutateAsync,
  }
}

function setup() {
  const client = new QueryClient()
  const capture = vi.fn<(writes: ReturnType<typeof useWrites>) => void>()
  function Harness() {
    capture(useWrites())
    return null
  }
  renderToStaticMarkup(
    <QueryClientProvider client={client}>
      <Harness />
    </QueryClientProvider>
  )

  const [[writes]] = capture.mock.calls

  const reviewKeys = (id: number) => [
    ["course", id],
    ["course-reviews", id, { page: 1 }],
    ["course-reviews", id, { page: 2, rating: 4 }],
  ]
  const keys = (id: number) => [
    ...reviewKeys(id),
    ["course-review-filters", id],
    ["course-review-trend", id],
  ]
  for (const key of [...keys(42), ...keys(43)]) client.setQueryData(key, {})
  function invalidated(id: number) {
    return keys(id).filter((key) => client.getQueryState(key)?.isInvalidated)
  }
  return { writes, keys, reviewKeys, invalidated }
}

describe("course queries after a review change", () => {
  it.each(["create", "edit", "remove"] as const)(
    "refreshes only the affected course after %s",
    async (action) => {
      const { writes, keys, invalidated } = setup()
      if (action === "create") await writes.create({ ...cmd, course_id: 42 })
      if (action === "edit") {
        await writes.edit({ ...target, cmd })
        expect(updateReview).toHaveBeenCalledWith(target.reviewID, cmd)
      }
      if (action === "remove") {
        await writes.remove(target)
        expect(deleteReview).toHaveBeenCalledWith(target.reviewID)
      }

      expect(invalidated(42)).toEqual(keys(42))
      expect(invalidated(43)).toEqual([])
    }
  )

  it("refreshes review text but not the rating aggregates for remarks", async () => {
    const { writes, reviewKeys, invalidated } = setup()
    await writes.remark({ ...target, cmd: { moderator_remark: "已核实" } })
    expect(invalidated(42)).toEqual(reviewKeys(42))
    expect(invalidated(43)).toEqual([])
  })

  it("keeps cached data fresh when submission fails", async () => {
    const { writes, invalidated } = setup()
    vi.mocked(createReview).mockRejectedValueOnce(new Error("提交失败"))
    await expect(writes.create({ ...cmd, course_id: 42 })).rejects.toThrow(
      "提交失败"
    )
    expect(invalidated(42)).toEqual([])
  })
})
