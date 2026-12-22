import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select"
import {
  defaultAuthEmailDomain,
  defaultAuthEmailDomains,
  normalizeAuthEmailPrefix,
} from "@/config/auth"

interface EmailPrefixInputProps {
  id: string
  label: string
  value: string
  onChange: (value: string) => void
  onBlur?: () => void
  autoComplete?: string
  placeholder?: string
  emailDomains?: readonly string[]
  emailDomain?: string
  onEmailDomainChange?: (value: string) => void
}

export function EmailPrefixInput({
  id,
  label,
  value,
  onChange,
  onBlur,
  autoComplete = "username",
  placeholder = "your",
  emailDomains = defaultAuthEmailDomains,
  emailDomain,
  onEmailDomainChange,
}: EmailPrefixInputProps) {
  const domains =
    emailDomains.length > 0 ? emailDomains : defaultAuthEmailDomains
  const selectedDomain =
    emailDomain && domains.includes(emailDomain)
      ? emailDomain
      : (domains[0] ?? defaultAuthEmailDomain)

  return (
    <div className="space-y-2">
      <Label htmlFor={id}>{label}</Label>
      <div className="flex">
        <Input
          id={id}
          type="text"
          inputMode="email"
          placeholder={placeholder}
          value={value}
          onChange={(e) =>
            onChange(normalizeAuthEmailPrefix(e.target.value, domains))
          }
          onBlur={onBlur}
          autoComplete={autoComplete}
          className="rounded-r-none"
        />
        {domains.length > 1 && onEmailDomainChange ? (
          <Select value={selectedDomain} onValueChange={onEmailDomainChange}>
            <SelectTrigger
              aria-label="邮箱后缀"
              className="h-9 shrink-0 rounded-l-none rounded-r-md border-l-0 bg-muted px-3 text-muted-foreground shadow-none"
            >
              <SelectValue />
            </SelectTrigger>
            <SelectContent align="end">
              {domains.map((domain) => (
                <SelectItem key={domain} value={domain}>
                  {domain}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
        ) : (
          <span className="inline-flex h-9 shrink-0 items-center rounded-r-md border border-l-0 border-input bg-muted px-3 text-sm text-muted-foreground">
            {selectedDomain}
          </span>
        )}
      </div>
    </div>
  )
}
