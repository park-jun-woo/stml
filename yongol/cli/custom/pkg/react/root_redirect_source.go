//ff:type feature=react type=model
//ff:what rootRedirectSource — router.tsx의 RootRedirect("/"를 로그인 상태에 따라 첫 화면으로) TS 원문
package react

// rootRedirectSource sends "/" to HOME when signed in and to ENTRY when not
// (each falling back to the other).
const rootRedirectSource = `/** "/" goes to the first screen of the current session state. */
function RootRedirect() {
  const status = useSessionStatus();
  if (status === 'checking') return null;
  const to = status === 'signedIn' ? (HOME ?? ENTRY) : (ENTRY ?? HOME);
  return to !== null ? <Navigate to={to} replace /> : null;
}
`
