import { Card, Metric, Text, Flex, Grid, Col } from '@tremor/react';
import { ArrowUpIcon, ArrowDownIcon, MinusIcon } from '@heroicons/react/24/solid';

export function MarketSummary({ indexes = [] }) {
  const gainers = indexes.filter(i => i.change_percent > 0).length;
  const losers = indexes.filter(i => i.change_percent < 0).length;
  const unchanged = indexes.filter(i => i.change_percent === 0).length;
  
  const avgChange = indexes.length > 0 
    ? (indexes.reduce((sum, i) => sum + (i.change_percent || 0), 0) / indexes.length) 
    : 0;

  return (
    <Card className="bg-bloomberg-card border border-bloomberg-border mb-6">
      <Text className="text-bloomberg-text-muted mb-2">Market Overview</Text>
      <Grid numItems={4} className="gap-4">
        <Col>
          <div className="flex items-center gap-2">
            <div className="p-2 bg-bloomberg-success/20 rounded-lg">
              <ArrowUpIcon className="w-5 h-5 text-bloomberg-success" />
            </div>
            <div>
              <Metric className="text-bloomberg-success">{gainers}</Metric>
              <Text className="text-bloomberg-text-muted">Gainers</Text>
            </div>
          </div>
        </Col>
        <Col>
          <div className="flex items-center gap-2">
            <div className="p-2 bg-bloomberg-danger/20 rounded-lg">
              <ArrowDownIcon className="w-5 h-5 text-bloomberg-danger" />
            </div>
            <div>
              <Metric className="text-bloomberg-danger">{losers}</Metric>
              <Text className="text-bloomberg-text-muted">Losers</Text>
            </div>
          </div>
        </Col>
        <Col>
          <div className="flex items-center gap-2">
            <div className="p-2 bg-bloomberg-warning/20 rounded-lg">
              <MinusIcon className="w-5 h-5 text-bloomberg-warning" />
            </div>
            <div>
              <Metric className="text-bloomberg-warning">{unchanged}</Metric>
              <Text className="text-bloomberg-text-muted">Unchanged</Text>
            </div>
          </div>
        </Col>
        <Col>
          <div className="flex items-center gap-2">
            <div className={`p-2 rounded-lg ${avgChange >= 0 ? 'bg-bloomberg-success/20' : 'bg-bloomberg-danger/20'}`}>
              {avgChange >= 0 ? (
                <ArrowUpIcon className="w-5 h-5 text-bloomberg-success" />
              ) : (
                <ArrowDownIcon className="w-5 h-5 text-bloomberg-danger" />
              )}
            </div>
            <div>
              <Metric className={avgChange >= 0 ? 'text-bloomberg-success' : 'text-bloomberg-danger'}>
                {avgChange >= 0 ? '+' : ''}{avgChange.toFixed(2)}%
              </Metric>
              <Text className="text-bloomberg-text-muted">Avg Change</Text>
            </div>
          </div>
        </Col>
      </Grid>
    </Card>
  );
}
