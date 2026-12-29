import { useCallback, useEffect, useState } from 'react';
import { PhoneView } from './phone/PhoneView';
import { TVView } from './tv/TVView';

interface Route {
  kind: 'tv' | 'join';
  code?: string;
  token?: string;
  takeover?: string;
}

function parseRoute(): Route {
  const path = window.location.pathname;
  const params = new URLSearchParams(window.location.search);

  const joinMatch = path.match(/^\/join\/?([A-Za-z0-9]{4})?/i);
  if (joinMatch) {
    return {
      kind: 'join',
      code: joinMatch[1]?.toUpperCase() || '',
      takeover: params.get('takeover') || '',
    };
  }

  const tvMatch = path.match(/^\/tv\/([A-Za-z0-9]{4})/i);
  if (tvMatch) {
    return {
      kind: 'tv',
      code: tvMatch[1].toUpperCase(),
      token: params.get('token') || '',
    };
  }

  return { kind: 'tv' };
}

export default function App() {
  const [route, setRoute] = useState<Route>(() => parseRoute());

  useEffect(() => {
    const onPop = () => setRoute(parseRoute());
    window.addEventListener('popstate', onPop);
    return () => window.removeEventListener('popstate', onPop);
  }, []);

  const handleNavigateTV = useCallback((code: string, token: string) => {
    const url = `/tv/${code}?token=${encodeURIComponent(token)}`;
    window.history.replaceState(null, '', url);
    setRoute({ kind: 'tv', code, token });
  }, []);

  if (route.kind === 'join') {
    return <PhoneView initialCode={route.code} takeoverToken={route.takeover} />;
  }

  return (
    <TVView
      initialCode={route.code}
      initialToken={route.token}
      onNavigateTV={handleNavigateTV}
    />
  );
}
