import { ClerkProvider, SignIn, SignOutButton, useAuth } from '@clerk/react';
import { useEffect, useState } from 'react';

const apiOrigin =
  import.meta.env.PUBLIC_API_ORIGIN ?? (import.meta.env.DEV ? 'http://localhost:8080' : '');

function Profile({ retry }: { retry: () => void }) {
  const { getToken } = useAuth();
  const [email, setEmail] = useState('');
  const [error, setError] = useState('');

  useEffect(() => {
    const controller = new AbortController();
    async function load() {
      try {
        const token = await getToken();
        if (!token) throw new Error('Missing session');
        const response = await fetch(new URL('/v1/auth/me', apiOrigin || window.location.origin), {
          headers: { Authorization: `Bearer ${token}` },
          signal: controller.signal,
          redirect: 'error',
          credentials: 'omit',
        });
        if (!response.ok) throw new Error('Profile request failed');
        const profile = await response.json();
        if (typeof profile.email !== 'string' || !profile.email) throw new Error('Missing email');
        if (!controller.signal.aborted) setEmail(profile.email);
      } catch {
        if (!controller.signal.aborted) setError('Could not load your account.');
      }
    }
    void load();
    return () => controller.abort();
  }, [getToken]);

  return (
    <section className="bg-card grid w-full max-w-sm gap-5 rounded-xl border p-8">
      <h1 className="text-xl font-semibold">Your account</h1>
      <output>{error || email || 'Loading your account…'}</output>
      {error && (
        <button className="underline" onClick={retry}>
          Try again
        </button>
      )}
      <SignOutButton>
        <button className="bg-primary text-primary-foreground rounded-md px-4 py-2">
          Sign out
        </button>
      </SignOutButton>
    </section>
  );
}

function Session() {
  const { isLoaded, isSignedIn, sessionId } = useAuth();
  const [attempt, setAttempt] = useState(0);
  if (!isLoaded) return <output>Loading sign-in…</output>;
  return isSignedIn ? (
    <Profile key={`${sessionId}-${attempt}`} retry={() => setAttempt((value) => value + 1)} />
  ) : (
    <SignIn routing="hash" withSignUp />
  );
}

export default function Account({ publishableKey }: { publishableKey: string }) {
  return (
    <ClerkProvider publishableKey={publishableKey} afterSignOutUrl="/">
      <Session />
    </ClerkProvider>
  );
}
