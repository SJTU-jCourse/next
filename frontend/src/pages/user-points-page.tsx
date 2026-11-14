import { useState } from "react"
import { EmptyState } from "@/components/common/empty-state"
import { PageHeader } from "@/components/common/page-header"
import { SectionHeader } from "@/components/common/section-header"
import { Skeleton } from "@/components/ui/skeleton"
import { PageShell } from "@/components/layout/page-shell"
import { PageTitle } from "@/components/common/page-title"
import { PointRecordList } from "@/components/point/point-record-list"
import { useUserPoints } from "@/hooks/use-point"
import { useAuth } from "@/contexts/auth-context"

export function UserPointsPage() {
  const { user } = useAuth()
  const [page] = useState(1)
  const [pageSize] = useState(20)
  const { data, isLoading } = useUserPoints(user?.id ?? 0, {
    page,
    page_size: pageSize,
  })

  if (!user) {
    return (
      <>
        <PageTitle>我的积分</PageTitle>
        <PageShell>
          <PageHeader title="我的积分" className="mb-6" />
          <EmptyState
            title="登录后查看积分"
            description="发表点评和被点赞都能积累积分"
          />
        </PageShell>
      </>
    )
  }

  return (
    <>
      <PageTitle>我的积分</PageTitle>
      <PageShell>
        <PageHeader
          title="我的积分"
          description={
            <>
              积分可在合作网站兑换使用，目前支持{" "}
              <a
                href="https://share.dyweb.sjtu.cn"
                target="_blank"
                rel="noreferrer"
                className="text-foreground underline underline-offset-4 transition-colors hover:text-primary"
              >
                传承·交大
              </a>
              。
            </>
          }
          className="mb-6"
        />

        <div className="mb-8 border-y bg-accent/40 px-4 py-5">
          <p className="text-meta text-muted-foreground">当前积分</p>
          {isLoading ? (
            <Skeleton className="mt-1.5 h-8 w-20" />
          ) : (
            <p className="mt-1 text-3xl leading-none font-semibold tabular-nums">
              {data?.total ?? 0}
            </p>
          )}
        </div>

        <section>
          <SectionHeader title="积分记录" className="mb-3" />
          {isLoading ? (
            <div className="space-y-2">
              {[...Array(5)].map((_, i) => (
                <Skeleton key={i} className="h-12 w-full" />
              ))}
            </div>
          ) : (
            <PointRecordList records={data?.records.items ?? []} />
          )}
        </section>
      </PageShell>
    </>
  )
}
