export const defaultAuthEmailDomains = [
  "@sjtu.edu.cn",
  "@alumni.sjtu.edu.cn",
] as const

export const defaultAuthEmailDomain: string = defaultAuthEmailDomains[0]

export const authPasswordPolicy = {
  minLength: 10,
} as const

export function parseAuthEmailDomains(value?: string | null): string[] {
  const domains = (value ?? "")
    .split(/[\s,]+/)
    .map((item) => item.trim().toLowerCase())
    .filter(
      (item) =>
        item.length > 1 && item.startsWith("@") && !item.slice(1).includes("@")
    )
  const unique = Array.from(new Set(domains))
  return unique.length > 0 ? unique : [...defaultAuthEmailDomains]
}

export function resolveAuthEmailDomain(
  domains: readonly string[],
  selected?: string
) {
  if (selected && domains.includes(selected)) return selected
  return domains[0] ?? defaultAuthEmailDomain
}

export function buildAuthEmail(
  prefix: string,
  domain = defaultAuthEmailDomain
) {
  return `${prefix.trim()}${domain}`
}

export function normalizeAuthEmailPrefix(
  value: string,
  domains: readonly string[] | string = defaultAuthEmailDomains
) {
  const domainList =
    typeof domains === "string" ? [domains] : Array.from(domains)
  const trimmed = value.trim()
  const lower = trimmed.toLowerCase()
  const matched = [...domainList]
    .sort((a, b) => b.length - a.length)
    .find((domain) => domain && lower.endsWith(domain.toLowerCase()))
  if (matched) {
    return trimmed.slice(0, -matched.length).split("@")[0].trim()
  }
  return trimmed.split("@")[0].trim()
}

export function getAuthEmailDomain(
  email: string,
  domains: readonly string[] = defaultAuthEmailDomains
) {
  const trimmed = email.trim().toLowerCase()
  if (!trimmed.includes("@")) return ""
  return (
    [...domains]
      .sort((a, b) => b.length - a.length)
      .find((domain) => trimmed.endsWith(domain.toLowerCase())) ?? ""
  )
}

export function validateAuthPassword(password: string) {
  if (/\s/.test(password)) {
    return "密码不能包含空白字符"
  }
  if (password.length < authPasswordPolicy.minLength) {
    return `密码至少 ${authPasswordPolicy.minLength} 位`
  }
  if (!/[A-Za-z]/.test(password)) {
    return "密码需要包含英文字母"
  }
  if (!/\d/.test(password)) {
    return "密码需要包含数字"
  }
  if (!/[^A-Za-z0-9]/.test(password)) {
    return "密码需要包含特殊字符"
  }
  return null
}
