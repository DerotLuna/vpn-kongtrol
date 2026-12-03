// The same primary face on both themes; no filter or silhouette substitution.
import lightUrl from '@brand/logo-kong.png'
import darkUrl from '@brand/logo-kong-on-dark.png'

export function Logo({ size = 32 }: { size?: number }) {
  return (
    <span className="k-logo" aria-hidden="true" style={{ width: size, height: size }}>
      <img className="k-logo__light" src={lightUrl} width={size} height={size} alt="" />
      <img className="k-logo__dark" src={darkUrl} width={size} height={size} alt="" />
    </span>
  )
}
