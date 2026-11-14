import { Link, Outlet } from "@tanstack/react-router"
import { brand } from "@/config/brand"

function PublicHeader() {
  return (
    <header className="sticky top-0 z-50 w-full border-b bg-background/95 backdrop-blur supports-[backdrop-filter]:bg-background/60">
      <div className="mx-auto flex h-14 max-w-page items-center px-3 sm:px-4">
        <Link
          to="/login"
          className="rounded-sm text-[0.9375rem] font-semibold tracking-tight focus-visible:ring-2 focus-visible:ring-ring/50 focus-visible:outline-none"
        >
          {brand.name}
        </Link>
      </div>
    </header>
  )
}

export function PublicLayout() {
  return (
    <div className="flex min-h-svh flex-col">
      <PublicHeader />
      <div className="flex-1">
        <Outlet />
      </div>
    </div>
  )
}
