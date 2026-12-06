"use client"

import { useEffect, useState } from "react"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import {
  fetchGittufPolicy,
  verifyGittufRefs,
  type GittufPolicyOverview,
  type GittufVerifyResult,
} from "@/lib/gittuf-api"
import type { RepositoryInfo } from "@/lib/repository-handler"

interface GittufPolicyPanelProps {
  repository: RepositoryInfo
  initialPolicy?: GittufPolicyOverview | null
  onDisconnect: () => void
}

// Principals can approve through the gittuf GitHub app with no signing key,
// which the policy records as an associated identity in custom metadata.
function hasGitHubAppIdentity(metadata?: Record<string, string>) {
  return Object.keys(metadata ?? {}).some((key) => key.includes("github-app"))
}

export default function GittufPolicyPanel({ repository, initialPolicy, onDisconnect }: GittufPolicyPanelProps) {
  const [policy, setPolicy] = useState<GittufPolicyOverview | null>(initialPolicy ?? null)
  const [policyError, setPolicyError] = useState("")
  const [isLoadingPolicy, setIsLoadingPolicy] = useState(!initialPolicy)

  const [refName, setRefName] = useState("main")
  const [verifyResult, setVerifyResult] = useState<GittufVerifyResult | null>(null)
  const [verifyError, setVerifyError] = useState("")
  const [isVerifying, setIsVerifying] = useState(false)

  useEffect(() => {
    if (initialPolicy) return
    let cancelled = false
    setIsLoadingPolicy(true)
    setPolicyError("")

    fetchGittufPolicy(repository)
      .then((overview) => {
        if (!cancelled) setPolicy(overview)
      })
      .catch((err) => {
        if (!cancelled) setPolicyError(err instanceof Error ? err.message : "Failed to load policy")
      })
      .finally(() => {
        if (!cancelled) setIsLoadingPolicy(false)
      })

    return () => {
      cancelled = true
    }
  }, [repository, initialPolicy])

  const handleVerify = async () => {
    setIsVerifying(true)
    setVerifyError("")
    setVerifyResult(null)
    try {
      const [result] = await verifyGittufRefs(repository, [refName.trim() || "main"])
      setVerifyResult(result)
    } catch (err) {
      setVerifyError(err instanceof Error ? err.message : "Verification failed")
    } finally {
      setIsVerifying(false)
    }
  }

  return (
    <div className="mx-auto flex max-w-5xl flex-col gap-6 px-4 py-6 md:px-8">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <h2 className="text-xl font-semibold text-gray-900">{repository.name}</h2>
          <p className="text-sm text-gray-500">Current gittuf policy, read with the gittuf library</p>
        </div>
        <Button variant="outline" onClick={onDisconnect}>
          Change repository
        </Button>
      </div>

      <section className="rounded-lg border p-4" aria-labelledby="verify-heading">
        <h3 id="verify-heading" className="mb-3 font-medium text-gray-900">
          Verify a branch
        </h3>
        <div className="flex flex-wrap items-center gap-2">
          <Input
            id="verify-ref"
            aria-label="Branch or ref to verify"
            className="max-w-xs"
            value={refName}
            onChange={(event) => setRefName(event.target.value)}
          />
          <Button onClick={handleVerify} disabled={isVerifying}>
            {isVerifying ? "Verifying..." : "Verify"}
          </Button>
        </div>
        <div aria-live="polite" className="mt-3 text-sm">
          {verifyResult?.verified && (
            <p className="text-green-700">✓ {verifyResult.ref} meets the gittuf policy</p>
          )}
          {verifyResult && !verifyResult.verified && (
            <p className="text-red-700">
              ✗ {verifyResult.ref} does not meet the policy: {verifyResult.error}
            </p>
          )}
          {verifyError && <p className="text-red-700">{verifyError}</p>}
        </div>
      </section>

      {isLoadingPolicy && <p className="text-sm text-gray-500">Loading policy...</p>}
      {policyError && (
        <p role="alert" className="rounded-lg border border-red-200 bg-red-50 p-4 text-sm text-red-700">
          {policyError}
        </p>
      )}

      {policy && (
        <>
          <section className="rounded-lg border p-4" aria-labelledby="rules-heading">
            <h3 id="rules-heading" className="mb-3 font-medium text-gray-900">
              Rules ({policy.rules.length})
            </h3>
            {policy.rules.length === 0 ? (
              <p className="text-sm text-gray-500">No rules in this policy yet.</p>
            ) : (
              <ul className="flex flex-col gap-3">
                {policy.rules.map((rule, index) => (
                  <li
                    key={`${rule.name}-${index}`}
                    className="rounded-md bg-gray-50 p-3"
                    style={{ marginLeft: `${rule.depth * 1.5}rem` }}
                  >
                    <div className="flex flex-wrap items-center gap-2">
                      <span className="font-medium text-gray-900">{rule.name}</span>
                      {rule.depth > 0 && <Badge variant="secondary">delegated</Badge>}
                      <span className="text-sm text-gray-600">
                        needs {rule.threshold} of {rule.principals.length}
                      </span>
                    </div>
                    <div className="mt-2 flex flex-wrap gap-1">
                      {rule.namespaces.map((namespace) => (
                        <code key={namespace} className="rounded bg-white px-1.5 py-0.5 text-xs text-gray-700">
                          {namespace}
                        </code>
                      ))}
                    </div>
                    <p className="mt-2 text-xs text-gray-500">Trusted: {rule.principals.join(", ")}</p>
                  </li>
                ))}
              </ul>
            )}
          </section>

          <section className="rounded-lg border p-4" aria-labelledby="principals-heading">
            <h3 id="principals-heading" className="mb-3 font-medium text-gray-900">
              People and keys ({policy.principals.length})
            </h3>
            <ul className="grid gap-2 sm:grid-cols-2">
              {policy.principals.map((principal) => (
                <li key={principal.id} className="flex items-center justify-between rounded-md bg-gray-50 px-3 py-2 text-sm">
                  <span className="text-gray-900">{principal.id}</span>
                  <span className="text-gray-500">
                    {principal.keyCount} {principal.keyCount === 1 ? "key" : "keys"}
                    {hasGitHubAppIdentity(principal.metadata) ? " · GitHub app" : ""}
                  </span>
                </li>
              ))}
            </ul>
          </section>

          <section className="rounded-lg border p-4" aria-labelledby="global-heading">
            <h3 id="global-heading" className="mb-3 font-medium text-gray-900">
              Global rules ({policy.globalRules.length})
            </h3>
            {policy.globalRules.length === 0 ? (
              <p className="text-sm text-gray-500">No global rules.</p>
            ) : (
              <ul className="flex flex-col gap-2 text-sm">
                {policy.globalRules.map((rule) => (
                  <li key={rule.name} className="rounded-md bg-gray-50 px-3 py-2">
                    <span className="font-medium text-gray-900">{rule.name}</span>
                    {rule.threshold ? <span className="text-gray-600"> · needs {rule.threshold}</span> : null}
                    {rule.namespaces?.length ? (
                      <span className="text-gray-500"> · {rule.namespaces.join(", ")}</span>
                    ) : null}
                  </li>
                ))}
              </ul>
            )}
          </section>
        </>
      )}
    </div>
  )
}
