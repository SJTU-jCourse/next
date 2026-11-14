import { useEffect, useRef, useState } from "react"
import { Link } from "@tanstack/react-router"
import { RiEditLine, RiShareLine, RiWrenchLine } from "@remixicon/react"
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
  AlertDialogTrigger,
} from "@/components/ui/alert-dialog"
import { Button } from "@/components/ui/button"
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu"
import { listItemPadding } from "@/components/common/list-item-styles"
import { useAuth } from "@/contexts/auth-context"
import { useDeleteReview } from "@/hooks/use-review"
import { VoteButtons } from "./vote-buttons"
import { ReviewContent } from "./review-content"
import { ReviewCardTime } from "./review-card-time"
import {
  ModeratorRemarkBanner,
  ModeratorRemarkDialog,
} from "./moderator-remark-dialog"
import type { ReviewDTO } from "@/api/review"

interface ReviewCardProps {
  review: ReviewDTO
  showCourse?: boolean
  showVoteButtons?: boolean
}

function getReviewUrl(reviewID: number) {
  const path = `/review/${reviewID}`
  if (typeof window === "undefined") return path
  return new URL(path, window.location.origin).toString()
}

async function copyText(text: string) {
  if (!navigator.clipboard?.writeText || !window.isSecureContext) {
    throw new Error("Clipboard API is unavailable")
  }

  await navigator.clipboard.writeText(text)
}

/**
 * 点评卡片。
 *
 * 视觉层级（重要）：正文 > 课程归属 > 元信息 > 操作。
 * 点评 ID 只在详情页作为锚点出现，列表里不展示——用户从不关心它，
 * 它唯一的作用是让管理员定位，而那属于后台场景。
 */
export function ReviewCard({
  review,
  showCourse = false,
  showVoteButtons = true,
}: ReviewCardProps) {
  const { user } = useAuth()
  const { mutateAsync: deleteReview } = useDeleteReview()
  const [copied, setCopied] = useState(false)
  const [remarkDialogOpen, setRemarkDialogOpen] = useState(false)
  const [manageMenuOpen, setManageMenuOpen] = useState(false)
  const [manageMenuSide, setManageMenuSide] = useState<"top" | "bottom">(
    "bottom"
  )
  const manageMenuTriggerRef = useRef<HTMLButtonElement | null>(null)
  const resetCopiedTimer = useRef<number | undefined>(undefined)
  const isAdmin = user?.is_admin() ?? false
  const canEdit =
    review.user_id != null &&
    user != null &&
    (user.id === review.user_id || isAdmin)
  const canManage = isAdmin

  useEffect(() => {
    return () => window.clearTimeout(resetCopiedTimer.current)
  }, [])

  async function handleShare() {
    try {
      await copyText(getReviewUrl(review.id))
      setCopied(true)
      window.clearTimeout(resetCopiedTimer.current)
      resetCopiedTimer.current = window.setTimeout(() => setCopied(false), 1600)
    } catch {
      setCopied(false)
    }
  }

  async function handleDelete() {
    await deleteReview(review.id)
  }

  function handleManageMenuOpenChange(open: boolean) {
    if (open && manageMenuTriggerRef.current) {
      const rect = manageMenuTriggerRef.current.getBoundingClientRect()
      setManageMenuSide(rect.top < window.innerHeight / 2 ? "bottom" : "top")
    }
    setManageMenuOpen(open)
  }

  return (
    <article className={`group ${listItemPadding}`}>
      <div className="space-y-2">
        <div className="flex items-start justify-between gap-4">
          <div className="min-w-0 space-y-1.5">
            {showCourse && review.course && (
              <Link
                to="/course/$courseID"
                params={{ courseID: String(review.course.id) }}
                className="flex flex-wrap items-baseline gap-x-2 gap-y-0.5 rounded-sm focus-visible:ring-2 focus-visible:ring-ring/50 focus-visible:outline-none"
              >
                <span className="text-item-title transition-colors group-hover:text-primary">
                  {review.course.name}
                </span>
                <span className="font-mono text-meta text-muted-foreground tabular-nums">
                  {review.course.code}
                </span>
                <span className="text-meta text-muted-foreground">
                  {review.course.main_teacher.name}
                </span>
              </Link>
            )}
          </div>
          <div className="flex shrink-0 items-center gap-2">
            <Link
              to="/review/$reviewID"
              params={{ reviewID: String(review.id) }}
              className="rounded-sm font-mono text-meta text-muted-foreground tabular-nums transition-colors hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring/50 focus-visible:outline-none"
              title={`点评 #${review.id}`}
            >
              #{review.id}
            </Link>
            <ReviewCardTime review={review} />
          </div>
        </div>

        <ModeratorRemarkBanner remark={review.moderator_remark} />

        <ReviewContent
          rating={review.rating}
          semester={review.semester}
          score={review.score}
          content={review.content}
        />

        <div className="flex items-center justify-between gap-2 pt-0.5">
          <div className="flex items-center gap-1">
            {showVoteButtons && (
              <VoteButtons
                reviewID={review.id}
                likeCount={review.vote.like_count}
                dislikeCount={review.vote.dislike_count}
                myVote={review.vote.my_vote}
              />
            )}
          </div>

          {/* 操作区默认低对比，hover 卡片时才显现——它们是次要动作 */}
          <div className="flex items-center gap-0.5 opacity-60 transition-opacity group-focus-within:opacity-100 group-hover:opacity-100">
            <Button
              type="button"
              variant="ghost"
              size="sm"
              onClick={handleShare}
              className="gap-1 text-meta text-muted-foreground"
              aria-label="复制点评链接"
              title="复制点评链接"
            >
              <RiShareLine data-icon="inline-start" />
              {copied && <span>已复制</span>}
            </Button>
            {canEdit && (
              <Button
                asChild
                variant="ghost"
                size="sm"
                className="size-8 text-muted-foreground"
                aria-label="修改点评"
                title="修改点评"
              >
                <Link
                  to="/review/$reviewID/edit"
                  params={{ reviewID: String(review.id) }}
                >
                  <RiEditLine className="size-4" />
                </Link>
              </Button>
            )}
            {canManage && (
              <DropdownMenu
                open={manageMenuOpen}
                onOpenChange={handleManageMenuOpenChange}
              >
                <DropdownMenuTrigger asChild>
                  <Button
                    ref={manageMenuTriggerRef}
                    variant="ghost"
                    size="sm"
                    className="size-8 text-muted-foreground"
                    aria-label="管理点评"
                  >
                    <RiWrenchLine className="size-4" />
                  </Button>
                </DropdownMenuTrigger>
                <DropdownMenuContent align="end" side={manageMenuSide}>
                  {isAdmin && (
                    <DropdownMenuItem onClick={() => setRemarkDialogOpen(true)}>
                      {review.moderator_remark ? "修改批注" : "添加批注"}
                    </DropdownMenuItem>
                  )}
                  <AlertDialog>
                    <AlertDialogTrigger asChild>
                      <DropdownMenuItem
                        className="text-destructive focus:text-destructive"
                        onSelect={(e) => e.preventDefault()}
                      >
                        删除点评
                      </DropdownMenuItem>
                    </AlertDialogTrigger>
                    <AlertDialogContent>
                      <AlertDialogHeader>
                        <AlertDialogTitle>确认删除</AlertDialogTitle>
                        <AlertDialogDescription>
                          删除后无法恢复，确定要删除这条点评吗？
                        </AlertDialogDescription>
                      </AlertDialogHeader>
                      <AlertDialogFooter>
                        <AlertDialogCancel>取消</AlertDialogCancel>
                        <AlertDialogAction
                          className="bg-destructive hover:bg-destructive/90"
                          onClick={handleDelete}
                        >
                          删除
                        </AlertDialogAction>
                      </AlertDialogFooter>
                    </AlertDialogContent>
                  </AlertDialog>
                </DropdownMenuContent>
              </DropdownMenu>
            )}
            {isAdmin && (
              <ModeratorRemarkDialog
                review={review}
                open={remarkDialogOpen}
                onOpenChange={setRemarkDialogOpen}
              />
            )}
          </div>
        </div>
      </div>
    </article>
  )
}
