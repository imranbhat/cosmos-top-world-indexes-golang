import { useWebSocket } from './hooks/useWebSocket';
import { Header } from './components/Header';
import { MarketSummary } from './components/MarketSummary';
import { IndexCard } from './components/IndexCard';
import { TopMovers } from './components/TopMovers';

function App() {
  const { data, isConnected } = useWebSocket();
  const { indexes, topMovers, timestamp } = data;

  return (
    <div className="min-h-screen bg-bloomberg-bg grid-pattern">
      <Header isConnected={isConnected} lastUpdate={timestamp} />
      
      <main className="max-w-7xl mx-auto px-6 pb-12">
        {/* Market Summary */}
        <MarketSummary indexes={indexes} />
        
        {/* Top Movers Section */}
        <section className="mb-8">
          <h2 className="text-lg font-semibold text-bloomberg-text mb-4 flex items-center gap-2">
            <span className="w-1 h-6 bg-bloomberg-accent rounded-full"></span>
            Top Movers
          </h2>
          <TopMovers leaders={topMovers.leaders} laggards={topMovers.laggards} />
        </section>
        
        {/* All Indexes Grid */}
        <section>
          <h2 className="text-lg font-semibold text-bloomberg-text mb-4 flex items-center gap-2">
            <span className="w-1 h-6 bg-bloomberg-accent rounded-full"></span>
            Global Indexes
            <span className="text-xs text-bloomberg-text-muted font-normal ml-2">
              ({indexes.length} tracked)
            </span>
          </h2>
          
          {indexes.length === 0 ? (
            <div className="text-center py-12">
              <div className="animate-pulse">
                <div className="w-16 h-16 mx-auto bg-bloomberg-border rounded-full flex items-center justify-center mb-4">
                  <svg className="w-8 h-8 text-bloomberg-text-muted animate-spin" fill="none" viewBox="0 0 24 24">
                    <circle className="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" strokeWidth="4"></circle>
                    <path className="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
                  </svg>
                </div>
                <p className="text-bloomberg-text-muted">Connecting to market data...</p>
              </div>
            </div>
          ) : (
            <div className="grid grid-cols-1 sm:grid-cols-2 md:grid-cols-3 lg:grid-cols-4 xl:grid-cols-5 gap-4">
              {indexes.map((index) => (
                <IndexCard key={index.symbol} index={index} />
              ))}
            </div>
          )}
        </section>
        
        {/* Footer */}
        <footer className="mt-12 pt-6 border-t border-bloomberg-border text-center">
          <p className="text-xs text-bloomberg-text-muted">
            Global-20 Index Monitor • Real-time data updates every 5 seconds
          </p>
          <p className="text-xs text-bloomberg-text-muted mt-1">
            Data for demonstration purposes only
          </p>
        </footer>
      </main>
    </div>
  );
}

export default App;
