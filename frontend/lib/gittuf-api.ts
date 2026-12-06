import type { RepositoryInfo } from "./repository-handler"

const apiBaseUrl = process.env.NEXT_PUBLIC_API_URL ?? "http://localhost:5000"

export interface GittufRule {
  name: string
  depth: number
  namespaces: string[]
  principals: string[]
  threshold: number
}

export interface GittufPrincipal {
  id: string
  keyCount: number
  metadata?: Record<string, string>
}

export interface GittufGlobalRule {
  name: string
  threshold?: number
  namespaces?: string[]
}

export interface GittufPolicyOverview {
  rules: GittufRule[]
  principals: GittufPrincipal[]
  globalRules: GittufGlobalRule[]
}

export interface GittufVerifyResult {
  ref: string
  verified: boolean
  error?: string
}

async function post<T>(endpoint: string, body: unknown): Promise<T> {
  const response = await fetch(`${apiBaseUrl}${endpoint}`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(body),
  })

  if (!response.ok) {
    const error = await response.json().catch(() => ({}))
    throw new Error(error.error || `Request to ${endpoint} failed`)
  }

  return response.json()
}

function repositoryBody(repository: RepositoryInfo) {
  return repository.type === "remote" ? { url: repository.path } : { path: repository.path }
}

export function fetchGittufPolicy(repository: RepositoryInfo): Promise<GittufPolicyOverview> {
  const endpoint = repository.type === "remote" ? "/gittuf/policy" : "/gittuf/policy-local"
  return post(endpoint, repositoryBody(repository))
}

export function verifyGittufRefs(repository: RepositoryInfo, refs: string[]): Promise<GittufVerifyResult[]> {
  const endpoint = repository.type === "remote" ? "/gittuf/verify" : "/gittuf/verify-local"
  return post(endpoint, { ...repositoryBody(repository), refs, latestOnly: true })
}
