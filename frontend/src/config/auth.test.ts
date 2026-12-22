import { describe, expect, it } from "vitest"
import {
  buildAuthEmail,
  defaultAuthEmailDomains,
  getAuthEmailDomain,
  normalizeAuthEmailPrefix,
  parseAuthEmailDomains,
  resolveAuthEmailDomain,
} from "./auth"

describe("auth email config", () => {
  it("supports both SJTU and alumni SJTU domains by default", () => {
    expect(defaultAuthEmailDomains).toEqual([
      "@sjtu.edu.cn",
      "@alumni.sjtu.edu.cn",
    ])
    expect(parseAuthEmailDomains("")).toEqual([...defaultAuthEmailDomains])
    expect(parseAuthEmailDomains("@sjtu.edu.cn, @alumni.sjtu.edu.cn")).toEqual([
      ...defaultAuthEmailDomains,
    ])
  })

  it("normalizes pasted email addresses using either suffix", () => {
    expect(normalizeAuthEmailPrefix("alice@sjtu.edu.cn")).toBe("alice")
    expect(normalizeAuthEmailPrefix("Alice@Alumni.SJTU.edu.cn")).toBe("Alice")
    expect(normalizeAuthEmailPrefix(" alice ")).toBe("alice")
  })

  it("builds and resolves the selected email domain", () => {
    expect(buildAuthEmail("alice", "@alumni.sjtu.edu.cn")).toBe(
      "alice@alumni.sjtu.edu.cn"
    )
    expect(
      resolveAuthEmailDomain(defaultAuthEmailDomains, "@alumni.sjtu.edu.cn")
    ).toBe("@alumni.sjtu.edu.cn")
    expect(resolveAuthEmailDomain(defaultAuthEmailDomains, "bad")).toBe(
      "@sjtu.edu.cn"
    )
    expect(
      getAuthEmailDomain("alice@alumni.sjtu.edu.cn", defaultAuthEmailDomains)
    ).toBe("@alumni.sjtu.edu.cn")
  })
})
