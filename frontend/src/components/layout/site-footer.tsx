import { Link } from "@tanstack/react-router"
import { brand } from "@/config/brand"

const footerLinks = [
  { to: "/about", label: "关于" },
  { to: "/faq", label: "常见问题" },
]

export function SiteFooter() {
  const year = new Date().getFullYear()

  return (
    <footer className="mt-8 border-t">
      <div className="mx-auto flex max-w-page flex-col gap-2 px-3 py-6 text-meta text-muted-foreground sm:flex-row sm:items-center sm:justify-between sm:px-4">
        <p>
          © {year} {brand.name}
        </p>
        <nav className="flex gap-4" aria-label="页脚导航">
          {footerLinks.map((link) => (
            <Link
              key={link.to}
              to={link.to}
              className="transition-colors hover:text-foreground"
            >
              {link.label}
            </Link>
          ))}
        </nav>
      </div>
    </footer>
  )
}
