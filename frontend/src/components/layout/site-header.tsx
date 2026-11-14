import { Link, useLocation, useNavigate } from "@tanstack/react-router"
import { useLayoutEffect, useRef, useState } from "react"
import { RiMenuLine, RiSearchLine } from "@remixicon/react"
import { UserMenu } from "@/components/auth/user-menu"
import { Button } from "@/components/ui/button"
import { useAuth } from "@/contexts/auth-context"
import {
  Command,
  CommandInput,
  CommandItem,
  CommandList,
} from "@/components/ui/command"
import {
  Popover,
  PopoverContent,
  PopoverTrigger,
} from "@/components/ui/popover"
import { brand } from "@/config/brand"
import {
  Sheet,
  SheetTrigger,
  SheetContent,
  SheetHeader,
  SheetTitle,
  SheetClose,
} from "@/components/ui/sheet"
import { cn } from "@/lib/utils"

type NavLinkItem = {
  to:
    | "/"
    | "/course"
    | "/teacher"
    | "/review"
    | "/course/hot"
    | "/admin/user"
    | "/admin/site-stat"
  label: string
  match: (p: string) => boolean
}

const navItems: NavLinkItem[] = [
  { to: "/", label: "首页", match: (p: string) => p === "/" },
  {
    to: "/course",
    label: "课程",
    match: (p: string) => p === "/course" || /^\/course\/\d+(?:\/|$)/.test(p),
  },
  {
    to: "/teacher",
    label: "教师",
    match: (p: string) => p.startsWith("/teacher"),
  },
  {
    to: "/review",
    label: "点评",
    match: (p: string) => p.startsWith("/review"),
  },
  {
    to: "/course/hot",
    label: "热门",
    match: (p: string) => p === "/course/hot",
  },
]

const adminNavItems: NavLinkItem[] = [
  {
    to: "/admin/user",
    label: "管理",
    match: (p: string) => p === "/admin/user" || p.startsWith("/admin/user/"),
  },
  {
    to: "/admin/site-stat",
    label: "统计",
    match: (p: string) =>
      p === "/admin/site-stat" || p.startsWith("/admin/site-stat/"),
  },
]

const searchTargets = [
  { label: "课程", path: "/course" },
  { label: "教师", path: "/teacher" },
  { label: "点评", path: "/review" },
] as const

function HeaderSearch() {
  const navigate = useNavigate()
  const [open, setOpen] = useState(false)
  const [query, setQuery] = useState("")
  const keyword = query.trim()

  function go(path: (typeof searchTargets)[number]["path"]) {
    if (!keyword) return

    void navigate({
      to: path,
      search: { q: keyword },
    })
    setOpen(false)
  }

  return (
    <Popover open={open} onOpenChange={setOpen}>
      <PopoverTrigger asChild>
        <Button
          type="button"
          variant="ghost"
          size="icon-sm"
          className="text-muted-foreground hover:text-foreground"
          aria-expanded={open}
          aria-label="搜索"
          data-shortcut-target="site-search"
        >
          <RiSearchLine />
        </Button>
      </PopoverTrigger>

      <PopoverContent
        align="end"
        sideOffset={8}
        className="w-[min(calc(100vw-2rem),20rem)]"
      >
        <Command shouldFilter={false} loop>
          <CommandInput
            autoFocus
            aria-label="搜索关键词"
            placeholder="搜索课程、教师或点评…"
            value={query}
            onValueChange={setQuery}
          />

          {keyword && (
            <CommandList>
              {searchTargets.map((target) => (
                <CommandItem
                  key={target.path}
                  value={target.path}
                  onSelect={() => go(target.path)}
                >
                  在{target.label}中搜索「{keyword}」
                </CommandItem>
              ))}
            </CommandList>
          )}
        </Command>
      </PopoverContent>
    </Popover>
  )
}

export function SiteHeader() {
  const { pathname } = useLocation()
  const { user } = useAuth()
  const [open, setOpen] = useState(false)
  const navRef = useRef<HTMLElement>(null)
  const visibleNavItems: NavLinkItem[] = user?.is_admin()
    ? [...navItems, ...adminNavItems]
    : navItems
  const activeIndex = visibleNavItems.findIndex((item) => item.match(pathname))
  const [navIndicator, setNavIndicator] = useState({
    left: 0,
    width: 0,
    opacity: 0,
  })

  useLayoutEffect(() => {
    function updateIndicator() {
      const nav = navRef.current
      const activeLink =
        nav?.querySelectorAll<HTMLElement>("[data-nav-item]")[activeIndex]

      if (!activeLink) {
        setNavIndicator((current) => ({ ...current, opacity: 0 }))
        return
      }

      setNavIndicator({
        left: activeLink.offsetLeft,
        width: activeLink.offsetWidth,
        opacity: 1,
      })
    }

    updateIndicator()
    window.addEventListener("resize", updateIndicator)
    return () => window.removeEventListener("resize", updateIndicator)
  }, [activeIndex])

  return (
    <header className="sticky top-0 z-50 w-full border-b bg-background/85 backdrop-blur-md supports-backdrop-filter:bg-background/72">
      <div className="mx-auto flex h-14 max-w-page items-center px-3 sm:px-4">
        <Link
          to="/"
          className="shrink-0 rounded-sm text-[0.9375rem] font-semibold tracking-tight focus-visible:ring-2 focus-visible:ring-ring/50 focus-visible:outline-none"
        >
          {brand.name}
        </Link>

        {/* 桌面导航 */}
        <nav
          ref={navRef}
          className="relative ml-7 hidden h-full gap-1 text-sm md:flex"
        >
          <span
            aria-hidden="true"
            className="pointer-events-none absolute bottom-0 h-0.5 rounded-full bg-primary transition-[left,width,opacity] duration-200 ease-out"
            style={navIndicator}
          />
          {visibleNavItems.map((item) => {
            const active = item.match(pathname)
            return (
              <Link
                key={item.to}
                to={item.to}
                data-nav-item
                aria-current={active ? "page" : undefined}
                className={cn(
                  "flex items-center rounded-md px-2.5 transition-colors focus-visible:ring-2 focus-visible:ring-ring/50 focus-visible:outline-none",
                  active
                    ? "font-medium text-primary"
                    : "text-muted-foreground hover:text-foreground"
                )}
              >
                {item.label}
              </Link>
            )
          })}
        </nav>

        <div className="ml-auto flex items-center gap-1">
          <HeaderSearch />

          {/* 移动端菜单 */}
          <Sheet open={open} onOpenChange={setOpen}>
            <SheetTrigger asChild>
              <Button
                variant="ghost"
                size="icon-sm"
                className="text-muted-foreground hover:text-foreground md:hidden"
                aria-label="打开导航菜单"
              >
                <RiMenuLine />
              </Button>
            </SheetTrigger>
            <SheetContent side="right">
              <SheetHeader>
                <SheetTitle>导航</SheetTitle>
              </SheetHeader>
              <nav className="flex flex-col gap-1 px-4">
                {visibleNavItems.map((item) => {
                  const active = item.match(pathname)
                  return (
                    <SheetClose asChild key={item.to}>
                      <Link
                        to={item.to}
                        aria-current={active ? "page" : undefined}
                        className={cn(
                          "rounded-md px-3 py-2 transition-colors",
                          active
                            ? "bg-primary/10 font-medium text-primary"
                            : "text-foreground hover:bg-accent hover:text-foreground"
                        )}
                      >
                        {item.label}
                      </Link>
                    </SheetClose>
                  )
                })}
              </nav>
            </SheetContent>
          </Sheet>

          <UserMenu />
        </div>
      </div>
    </header>
  )
}
