import { beforeEach, describe, expect, it, vi } from "vitest"

describe("visibility API", () => {
  beforeEach(() => {
    vi.resetModules()
    vi.unstubAllGlobals()
  })

  it("calls hide and unhide endpoints with the expected methods and payload", async () => {
    const fetchMock = vi.fn(
      async (...[input]: [RequestInfo | URL, RequestInit?]) => {
        if (requestURL(input) === "/api/auth/csrf") {
          return new Response(null, {
            status: 204,
            headers: { "X-CSRF-Token": "token-1" },
          })
        }
        return new Response(JSON.stringify({ message: "ok" }), {
          status: 200,
          headers: { "Content-Type": "application/json" },
        })
      }
    )
    vi.stubGlobal("fetch", fetchMock)

    const courseApi = await import("./course")
    const teacherApi = await import("./teacher")

    await courseApi.hideCourse(11, { reason: "应教师要求隐藏该课程" })
    await courseApi.unhideCourse(11)
    await teacherApi.hideTeacher(22, { reason: "应教师要求隐藏所有课程" })
    await teacherApi.unhideTeacher(22)

    const calls = fetchMock.mock.calls.filter(
      ([input]) => requestURL(input) !== "/api/auth/csrf"
    )
    expect(calls).toHaveLength(4)

    expect(requestURL(calls[0][0])).toBe("/api/course/11/hidden")
    expect(calls[0][1]?.method).toBe("PUT")
    expect(JSON.parse(requestBody(calls[0][1]))).toEqual({
      reason: "应教师要求隐藏该课程",
    })

    expect(requestURL(calls[1][0])).toBe("/api/course/11/hidden")
    expect(calls[1][1]?.method).toBe("DELETE")

    expect(requestURL(calls[2][0])).toBe("/api/teacher/22/hidden")
    expect(calls[2][1]?.method).toBe("PUT")
    expect(JSON.parse(requestBody(calls[2][1]))).toEqual({
      reason: "应教师要求隐藏所有课程",
    })

    expect(requestURL(calls[3][0])).toBe("/api/teacher/22/hidden")
    expect(calls[3][1]?.method).toBe("DELETE")
  })
})

function requestURL(input: RequestInfo | URL) {
  if (typeof input === "string") return input
  if (input instanceof URL) return input.href
  return input.url
}

function requestBody(init: RequestInit | undefined) {
  if (typeof init?.body !== "string") {
    throw new Error("expected JSON string body")
  }
  return init.body
}
