interface LogoProps {
  /** 'icon' = only the mark; 'wordmark' = only text; 'full' = mark + text */
  variant?: 'icon' | 'wordmark' | 'full';
  size?: number;
  className?: string;
}

/** The indigo rounded-square mark with the N letter */
function LogoMark({ size = 36 }: { size?: number }) {
  return (
    <svg
      width={size}
      height={size}
      viewBox="0 0 48 48"
      fill="none"
      xmlns="http://www.w3.org/2000/svg"
      aria-hidden="true"
    >
      <defs>
        <linearGradient id="notinhas-bg" x1="0" y1="0" x2="48" y2="48" gradientUnits="userSpaceOnUse">
          <stop stopColor="#818CF8" />
          <stop offset="1" stopColor="#6366F1" />
        </linearGradient>
      </defs>

      {/* Rounded square background */}
      <rect width="48" height="48" rx="12" fill="url(#notinhas-bg)" />

      {/* N — left vertical (white) */}
      <line x1="13" y1="12" x2="13" y2="36" stroke="white" strokeWidth="4.5" strokeLinecap="round" />

      {/* N — right vertical (white) */}
      <line x1="35" y1="12" x2="35" y2="36" stroke="white" strokeWidth="4.5" strokeLinecap="round" />

      {/* N — diagonal (emerald accent — the WhatsApp "bridge") */}
      <line x1="13" y1="12" x2="35" y2="36" stroke="#34D399" strokeWidth="4" strokeLinecap="round" />
    </svg>
  );
}

/** The text wordmark "notinhas" */
function LogoText({ size = 'lg' }: { size?: 'sm' | 'md' | 'lg' | 'xl' }) {
  const textClass = {
    sm: 'text-base',
    md: 'text-lg',
    lg: 'text-xl',
    xl: 'text-2xl',
  }[size];

  return (
    <span
      className={`${textClass} font-bold tracking-tight text-brand-900 select-none`}
      style={{ letterSpacing: '-0.02em' }}
    >
      notinhas
    </span>
  );
}

/**
 * notinhas logo — supports three variants:
 * - `full` (default): mark + wordmark side by side
 * - `icon`: only the indigo square mark
 * - `wordmark`: only the text
 */
export default function Logo({ variant = 'full', size = 36, className = '' }: LogoProps) {
  if (variant === 'icon') {
    return (
      <span className={`inline-flex ${className}`} aria-label="notinhas">
        <LogoMark size={size} />
      </span>
    );
  }

  if (variant === 'wordmark') {
    return (
      <span className={`inline-flex items-center ${className}`}>
        <LogoText />
      </span>
    );
  }

  // full
  const textSize = size <= 28 ? 'sm' : size <= 36 ? 'md' : size <= 44 ? 'lg' : 'xl';
  return (
    <span className={`inline-flex items-center gap-2.5 ${className}`} aria-label="notinhas">
      <LogoMark size={size} />
      <LogoText size={textSize} />
    </span>
  );
}
