import type { ReactNode } from "react"
import { Badge } from "@/components/ui/badge"
import { cn } from "@/lib/utils"

/**
 * 课程元信息徽章。
 *
 * 设计约束：这里刻意不给学分/语言/类别/年级分别配不同色相。颜色在点评站里
 * 应当只承载一种含义（评分高低、操作状态），拿六种色相去装饰四个并列字段，
 * 读者会自动把它们解读成"有区别的重要性"，而实际上没有。
 *
 * 因此：全部用中性徽章，靠文字本身区分。只有「学分」因为直接影响选课决策，
 * 给一档更实的底色。
 */

type CourseBadgeTone = "neutral" | "strong"

const courseBadgeTones: Record<CourseBadgeTone, string> = {
  neutral: "border-border/70 bg-muted/60 text-muted-foreground",
  strong: "border-transparent bg-secondary text-secondary-foreground",
}

interface CourseBadgeProps {
  children: ReactNode
  tone?: CourseBadgeTone
  className?: string
}

export function CourseBadge({
  children,
  tone = "neutral",
  className,
}: CourseBadgeProps) {
  return (
    <Badge
      variant="outline"
      className={cn(
        "rounded-sm font-normal",
        courseBadgeTones[tone],
        className
      )}
    >
      {children}
    </Badge>
  )
}

interface CourseSemesterBadgeProps {
  semester: string
  className?: string
}

/**
 * 学期徽章。学期是一串技术格式的编号（2025-2026-1），用等宽字体帮读者
 * 对齐比较，视觉上比正文更"弱"——它是参考信息，不是标题。
 */
export function CourseSemesterBadge({
  semester,
  className,
}: CourseSemesterBadgeProps) {
  return (
    <CourseBadge className={cn("font-mono tabular-nums", className)}>
      {semester}
    </CourseBadge>
  )
}

interface CourseBadgesProps {
  credit: number
  language?: string
  categories?: string[]
  targetYears?: string[]
  categoryLimit?: number
  className?: string
}

export function CourseBadges({
  credit,
  language,
  categories,
  targetYears,
  categoryLimit,
  className,
}: CourseBadgesProps) {
  const visibleCategories =
    categoryLimit === undefined
      ? categories
      : categories?.slice(0, categoryLimit)

  return (
    <div className={cn("flex flex-wrap items-center gap-1.5", className)}>
      <CourseBadge tone="strong">{credit} 学分</CourseBadge>
      {language && language.trim() && <CourseBadge>{language}</CourseBadge>}
      {visibleCategories?.map((category) => (
        <CourseBadge key={category}>{category}</CourseBadge>
      ))}
      {targetYears?.map((targetYear) => (
        <CourseBadge key={targetYear}>{targetYear}</CourseBadge>
      ))}
    </div>
  )
}
