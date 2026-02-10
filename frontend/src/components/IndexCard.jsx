import { ArrowUpIcon, ArrowDownIcon } from '@heroicons/react/24/solid';

const countryFlags = {
  'USA': '🇺🇸',
  'UK': '🇬🇧',
  'Germany': '🇩🇪',
  'France': '🇫🇷',
  'Japan': '🇯🇵',
  'Hong Kong': '🇭🇰',
  'China': '🇨🇳',
  'Saudi Arabia': '🇸🇦',
  'India': '🇮🇳',
  'Australia': '🇦🇺',
  'Canada': '🇨🇦',
  'Brazil': '🇧🇷',
  'South Korea': '🇰🇷',
  'Taiwan': '🇹🇼',
  'Singapore': '🇸🇬',
  'Netherlands': '🇳🇱',
  'Switzerland': '🇨🇭',
};

export function IndexCard({ index }) {
  const isPositive = index.change_percent >= 0;
  const changeClass = isPositive ? 'text-bloomberg-success' : 'text-bloomberg-danger';
  const glowClass = isPositive ? 'glow-green' : 'glow-red';

  return (
    <div className="index-card bg-bloomberg-card border border-bloomberg-border rounded-lg p-4 hover:border-bloomberg-accent transition-all">
      <div className="flex justify-between items-start mb-3">
        <div>
          <div className="flex items-center gap-2">
            <span className="text-xl">{countryFlags[index.country] || '🏳️'}</span>
            <h3 className="font-semibold text-bloomberg-text">{index.symbol}</h3>
          </div>
          <p className="text-xs text-bloomberg-text-muted truncate max-w-[150px]">{index.name}</p>
        </div>
        <div className={`flex items-center gap-1 px-2 py-1 rounded ${isPositive ? 'bg-bloomberg-success/20' : 'bg-bloomberg-danger/20'}`}>
          {isPositive ? (
            <ArrowUpIcon className="w-3 h-3 text-bloomberg-success" />
          ) : (
            <ArrowDownIcon className="w-3 h-3 text-bloomberg-danger" />
          )}
          <span className={`text-xs font-medium ${changeClass}`}>
            {isPositive ? '+' : ''}{index.change_percent?.toFixed(2)}%
          </span>
        </div>
      </div>
      
      <div className={`font-mono text-2xl font-bold ${changeClass} ${glowClass}`}>
        {index.price?.toLocaleString(undefined, { minimumFractionDigits: 2, maximumFractionDigits: 2 })}
      </div>
      
      <div className="flex justify-between mt-3 text-xs text-bloomberg-text-muted">
        <span>H: <span className="text-bloomberg-success">{index.day_high?.toLocaleString()}</span></span>
        <span>L: <span className="text-bloomberg-danger">{index.day_low?.toLocaleString()}</span></span>
      </div>
      
      <div className="mt-2 text-xs text-bloomberg-text-muted">
        Change: <span className={changeClass}>{isPositive ? '+' : ''}{index.change?.toFixed(2)}</span>
      </div>
    </div>
  );
}
