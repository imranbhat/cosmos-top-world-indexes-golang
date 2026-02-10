import { Card, Title, BarChart, Subtitle } from '@tremor/react';
import { ArrowTrendingUpIcon, ArrowTrendingDownIcon } from '@heroicons/react/24/solid';

export function TopMovers({ leaders = [], laggards = [] }) {
  const leadersData = leaders.map(l => ({
    name: l.symbol,
    'Change %': Math.abs(l.change_percent || 0),
  }));

  const laggardsData = laggards.map(l => ({
    name: l.symbol,
    'Change %': Math.abs(l.change_percent || 0),
  }));

  return (
    <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
      {/* Leaders */}
      <Card className="bg-bloomberg-card border border-bloomberg-border">
        <div className="flex items-center gap-2 mb-4">
          <ArrowTrendingUpIcon className="w-6 h-6 text-bloomberg-success" />
          <Title className="text-bloomberg-text">Top 5 Leaders</Title>
        </div>
        <Subtitle className="text-bloomberg-text-muted mb-4">Best performing indexes today</Subtitle>
        
        <BarChart
          data={leadersData}
          index="name"
          categories={['Change %']}
          colors={['emerald']}
          yAxisWidth={48}
          showAnimation={true}
          className="h-48"
        />
        
        <div className="mt-4 space-y-2">
          {leaders.map((leader, idx) => (
            <div key={leader.symbol} className="flex justify-between items-center py-2 border-b border-bloomberg-border last:border-0">
              <div className="flex items-center gap-2">
                <span className="text-bloomberg-text-muted font-mono">#{idx + 1}</span>
                <span className="font-semibold text-bloomberg-text">{leader.symbol}</span>
                <span className="text-xs text-bloomberg-text-muted">{leader.name}</span>
              </div>
              <span className="font-mono text-bloomberg-success font-bold">
                +{leader.change_percent?.toFixed(2)}%
              </span>
            </div>
          ))}
        </div>
      </Card>

      {/* Laggards */}
      <Card className="bg-bloomberg-card border border-bloomberg-border">
        <div className="flex items-center gap-2 mb-4">
          <ArrowTrendingDownIcon className="w-6 h-6 text-bloomberg-danger" />
          <Title className="text-bloomberg-text">Top 5 Laggards</Title>
        </div>
        <Subtitle className="text-bloomberg-text-muted mb-4">Worst performing indexes today</Subtitle>
        
        <BarChart
          data={laggardsData}
          index="name"
          categories={['Change %']}
          colors={['red']}
          yAxisWidth={48}
          showAnimation={true}
          className="h-48"
        />
        
        <div className="mt-4 space-y-2">
          {laggards.map((laggard, idx) => (
            <div key={laggard.symbol} className="flex justify-between items-center py-2 border-b border-bloomberg-border last:border-0">
              <div className="flex items-center gap-2">
                <span className="text-bloomberg-text-muted font-mono">#{idx + 1}</span>
                <span className="font-semibold text-bloomberg-text">{laggard.symbol}</span>
                <span className="text-xs text-bloomberg-text-muted">{laggard.name}</span>
              </div>
              <span className="font-mono text-bloomberg-danger font-bold">
                {laggard.change_percent?.toFixed(2)}%
              </span>
            </div>
          ))}
        </div>
      </Card>
    </div>
  );
}
