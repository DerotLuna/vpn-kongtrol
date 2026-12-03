export async function githubStars(fetcher: typeof fetch = fetch): Promise<number | null> {
  try {
    const response = await fetcher('https://api.github.com/repos/DerotLuna/vpn-kongtrol', {
      headers: { Accept: 'application/vnd.github+json', 'User-Agent': 'kongtrol-landing-build' },
      signal: AbortSignal.timeout(5000),
    })
    if (!response.ok) return null
    const data = await response.json() as { stargazers_count?: unknown }
    return typeof data.stargazers_count === 'number' && Number.isSafeInteger(data.stargazers_count)
      && data.stargazers_count >= 0 ? data.stargazers_count : null
  } catch { return null }
}
