//ff:type feature=react type=model
//ff:what guardSource — router.tsx의 Guard 컴포넌트(auth·guest·roles 접근 가드) TS 원문
package react

// guardSource is the access guard route element of router.tsx. While the
// stored session is being renewed it draws nothing; a signed-out visitor of
// an auth or role page goes to ENTRY, a signed-in visitor of a guest page
// goes to HOME, and a missing role goes to HOME (or draws nothing on HOME).
const guardSource = `/** Access guard above the pages of one sitemap access level. */
function Guard({ access, roles }: { access: string; roles: readonly string[] }) {
  const status = useSessionStatus();
  const claims = useClaims();
  const location = useLocation();
  if (status === 'checking') return null;
  const signedIn = status === 'signedIn';
  if ((access === 'auth' || roles.length > 0) && !signedIn) {
    return ENTRY !== null ? <Navigate to={ENTRY} replace /> : null;
  }
  if (access === 'guest' && signedIn) {
    return HOME !== null ? <Navigate to={HOME} replace /> : <Outlet />;
  }
  if (!hasRole(claims, roles)) {
    return HOME !== null && location.pathname !== HOME ? <Navigate to={HOME} replace /> : null;
  }
  return <Outlet />;
}
`
