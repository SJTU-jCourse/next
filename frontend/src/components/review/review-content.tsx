import { CourseSemesterBadge } from "@/components/course/course-badges"
import { Stars } from "@/components/common/stars"
import { SafeMarkdown } from "./safe-markdown"

interface ReviewContentProps {
  rating: number
  semester?: string
  score?: string
  content: string
}

/**
 * 点评正文。
 *
 * 阅读宽度：点评正文限制在 `--container-read` 内。1440px 全宽下中文一行能排到
 * 90 字以上，眼睛需要来回找行首，这是阅读体验最直接的伤害。栏宽之外留白即可，
 * 不需要拉伸正文去填满。
 */
export function ReviewContent({
  rating,
  semester,
  score,
  content,
}: ReviewContentProps) {
  return (
    <div className="space-y-2">
      <div className="flex flex-wrap items-center gap-x-2 gap-y-1 text-meta text-muted-foreground">
        <Stars value={rating} size="xs" />
        {semester && <CourseSemesterBadge semester={semester} />}
        {score && (
          <span className="tabular-nums">
            成绩 <span className="font-medium text-foreground">{score}</span>
          </span>
        )}
      </div>

      <div className="review-markdown prose prose-sm max-w-full min-w-0 text-body dark:prose-invert">
        <SafeMarkdown content={content} />
      </div>
    </div>
  )
}
