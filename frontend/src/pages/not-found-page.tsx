import { Link } from "@tanstack/react-router"
import { Button } from "@/components/ui/button"
import { PageShell } from "@/components/layout/page-shell"
import { PageTitle } from "@/components/common/page-title"

export function NotFoundPage() {
  return (
    <>
      <PageTitle>页面不存在</PageTitle>
      <PageShell showAnnouncements={false}>
        <div className="mx-auto flex min-h-[calc(100svh-15rem)] max-w-md flex-col items-center justify-center py-16 text-center">
          <p className="text-meta font-medium text-muted-foreground">404</p>
          <h1 className="mt-2 text-page-title">页面不存在</h1>
          <p className="mt-2 text-meta leading-6 text-muted-foreground">
            这个链接可能已经失效，或者地址输入有误。
          </p>
          <div className="mt-6 flex flex-col gap-2 sm:flex-row">
            <Button asChild>
              <Link to="/">返回首页</Link>
            </Button>
            <Button asChild variant="outline">
              <Link to="/course">浏览课程</Link>
            </Button>
          </div>
        </div>
      </PageShell>
    </>
  )
}
