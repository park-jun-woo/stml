//ff:type feature=react type=model
//ff:what sampleTSXFiles — 시험 사이트 컴포넌트 구현(components/<name>.tsx 원문)
package react

// sampleTSXFiles are the sample components as a project would write them
// (design §11).
var sampleTSXFiles = map[string]string{
	"app-nav": `import type { AppNavProps } from '../stml/contracts';

export function AppNav({ menu, onLogout }: AppNavProps) {
  return (
    <nav>
      <ul>
        {(menu ?? []).map((item) => (
          <li key={item.label}>{item.href ? <a href={item.href}>{item.label}</a> : item.label}</li>
        ))}
      </ul>
      <button type="button" onClick={onLogout}>
        Sign out
      </button>
    </nav>
  );
}
`,
	"login-form": `import { useState } from 'react';
import type { LoginFormProps } from '../stml/contracts';

export function LoginForm({ onSubmit }: LoginFormProps) {
  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');
  return (
    <form
      onSubmit={(event) => {
        event.preventDefault();
        onSubmit?.({ email, password });
      }}
    >
      <input value={email} onChange={(event) => setEmail(event.target.value)} />
      <input type="password" value={password} onChange={(event) => setPassword(event.target.value)} />
      <button type="submit">Sign in</button>
    </form>
  );
}
`,
	"post-list": `import { Link } from 'react-router';
import type { PostListProps } from '../stml/contracts';

export function PostList({ posts, onSearch, links }: PostListProps) {
  if (posts.pending) return <p>Loading</p>;
  if (posts.error) return <p>Error {posts.error.status}</p>;
  const detail = links?.['post-detail'] ?? '';
  return (
    <div>
      <input onChange={(event) => onSearch?.(event.target.value)} />
      <ul>
        {(posts.data ?? []).map((post) => (
          <li key={post.id}>
            <Link to={detail.replace(':PostID', post.id)}>{post.title}</Link>
          </li>
        ))}
      </ul>
    </div>
  );
}
`,
	"post-form": `import { useState } from 'react';
import type { PostFormProps } from '../stml/contracts';

export function PostForm({ onSubmit }: PostFormProps) {
  const [title, setTitle] = useState('');
  return (
    <form
      onSubmit={(event) => {
        event.preventDefault();
        onSubmit?.({ title, body: '' });
      }}
    >
      <input value={title} onChange={(event) => setTitle(event.target.value)} />
      <button type="submit">Post</button>
    </form>
  );
}
`,
	"post-view": `import type { PostViewProps } from '../stml/contracts';
import { shortTitle } from './_format';

export function PostView({ post, onDelete }: PostViewProps) {
  return (
    <article>
      <h1>{shortTitle(post.data?.title)}</h1>
      <p>{post.data?.body}</p>
      <button type="button" onClick={() => onDelete?.({ reason: 'user' })}>
        Delete
      </button>
    </article>
  );
}
`,
	"profile-card": `import type { ProfileCardProps } from '../stml/contracts';

export function ProfileCard({ me, greeting, userId, title }: ProfileCardProps) {
  return (
    <section>
      <h2>
        {title?.data ?? ''} {greeting?.data}
      </h2>
      <p>
        {me.data?.name} ({userId?.data})
      </p>
    </section>
  );
}
`,
	"notice": `import type { NoticeProps } from '../stml/contracts';

export function Notice({ message }: NoticeProps) {
  return <p>{message?.data}</p>;
}
`,
	"revoke-button": `import type { RevokeButtonProps } from '../stml/contracts';

export function RevokeButton({ onRevoke }: RevokeButtonProps) {
  return (
    <button type="button" onClick={() => onRevoke?.(true)}>
      Sign out everywhere
    </button>
  );
}
`,
}
