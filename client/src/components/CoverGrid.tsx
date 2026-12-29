import { GRID_COORDS } from '../types';

interface CoverGridProps {
  category?: string;
  words?: string[];
  redacted?: boolean;
  targetIndex?: number;
  missedIndices?: number[];
  interactive?: boolean;
  compact?: boolean;
  selectedIndex?: number | null;
  onSelectWord?: (index: number) => void;
}

export function CoverGrid({
  category,
  words,
  redacted = false,
  targetIndex,
  missedIndices = [],
  interactive = false,
  compact = false,
  selectedIndex = null,
  onSelectWord,
}: CoverGridProps) {
  const missedSet = new Set(missedIndices);
  const cells = Array.from({ length: 16 }, (_, i) => ({
    index: i,
    coord: GRID_COORDS[i],
    word: words?.[i] ?? '',
  }));

  return (
    <section
      className={`cover-grid-shell ${compact ? 'cover-grid-compact' : ''} ${redacted ? 'is-redacted' : ''}`}
      aria-label={category ? `Cover Grid: ${category}` : 'Cover Grid'}
    >
      <header className="cover-grid-header">
        <span className="cover-grid-stamp">
          {redacted ? 'CLASSIFIED // BLACKOUT ACTIVE' : 'COVER GRID // 4×4 MATRIX'}
        </span>
        <h2 className="cover-grid-category">{category || 'AWAITING BRIEFING'}</h2>
      </header>

      <div className="cover-grid-matrix">
        {cells.map(({ index, coord, word }) => {
          const isTarget = !redacted && targetIndex === index;
          const isMissed = missedSet.has(index);
          const isSelected = selectedIndex === index;
          const disabled = !interactive || redacted || isMissed;

          const className = [
            'cover-cell',
            isTarget ? 'is-target' : '',
            isMissed ? 'is-missed' : '',
            isSelected ? 'is-selected' : '',
            interactive && !disabled ? 'is-interactive' : '',
            redacted ? 'is-redacted-cell' : '',
          ]
            .filter(Boolean)
            .join(' ');

          if (interactive) {
            return (
              <button
                key={coord}
                type="button"
                className={className}
                disabled={disabled}
                onClick={() => onSelectWord?.(index)}
              >
                <span className="cover-cell-coord">{coord}</span>
                <span className="cover-cell-word">
                  {redacted ? 'REDACTED' : word}
                </span>
                {isMissed && <span className="cover-cell-badge miss">MISS</span>}
                {isTarget && <span className="cover-cell-badge target">TARGET</span>}
              </button>
            );
          }

          return (
            <div key={coord} className={className}>
              <span className="cover-cell-coord">{coord}</span>
              <span className="cover-cell-word">
                {redacted ? '████████' : word}
              </span>
              {isMissed && <span className="cover-cell-badge miss">MISS</span>}
              {isTarget && <span className="cover-cell-badge target">TARGET</span>}
            </div>
          );
        })}
      </div>
    </section>
  );
}
