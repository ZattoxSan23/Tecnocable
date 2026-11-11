type Glyph = 'back' | 'replay' | 'play' | 'pause' | 'forward' | 'subtitles' | 'next';

export function PlayerGlyph({ name }: { name: Glyph }) {
  if (name === 'play') return <svg aria-hidden="true" viewBox="0 0 24 24" className="player-glyph"><path fill="currentColor" d="M8 5v14l11-7z" /></svg>;
  if (name === 'pause') return <svg aria-hidden="true" viewBox="0 0 24 24" className="player-glyph"><path fill="currentColor" d="M6 5h4v14H6zm8 0h4v14h-4z" /></svg>;
  if (name === 'back') return <svg aria-hidden="true" viewBox="0 0 24 24" className="player-glyph"><path fill="none" stroke="currentColor" strokeWidth="2.2" strokeLinecap="round" strokeLinejoin="round" d="M20 12H4m7-7-7 7 7 7" /></svg>;
  if (name === 'subtitles') return <svg aria-hidden="true" viewBox="0 0 24 24" className="player-glyph"><rect x="2.5" y="4.5" width="19" height="15" rx="2" fill="none" stroke="currentColor" strokeWidth="1.7" /><path d="M5 12h6v2H5zm8 0h6v2h-6zM5 16h9v2H5zm11 0h3v2h-3z" fill="currentColor" /></svg>;
  if (name === 'next') return <svg aria-hidden="true" viewBox="0 0 24 24" className="player-glyph"><path fill="currentColor" d="M5 5v14l10-7L5 5zm12 0h3v14h-3z" /></svg>;
  return <svg aria-hidden="true" viewBox="0 0 48 48" className="player-glyph player-glyph-seek">
    {name === 'replay'
      ? <path d="M15 13a17 17 0 1 1-7 14M15 13V5M15 13H7" fill="none" stroke="currentColor" strokeWidth="3" strokeLinecap="round" strokeLinejoin="round" />
      : <path d="M33 13a17 17 0 1 0 7 14M33 13V5M33 13h8" fill="none" stroke="currentColor" strokeWidth="3" strokeLinecap="round" strokeLinejoin="round" />}
    <text x="24" y="30" textAnchor="middle" fill="currentColor" fontSize="16" fontWeight="700">10</text>
  </svg>;
}
