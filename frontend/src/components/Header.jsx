import { SignalIcon, SignalSlashIcon } from '@heroicons/react/24/solid';

export function Header({ isConnected, lastUpdate }) {
  const formattedTime = lastUpdate 
    ? new Date(lastUpdate).toLocaleTimeString() 
    : '--:--:--';

  return (
    <header className="glass sticky top-0 z-50 px-6 py-4 mb-6">
      <div className="max-w-7xl mx-auto flex justify-between items-center">
        <div className="flex items-center gap-4">
          <div className="flex items-center gap-2">
            <div className="w-10 h-10 bg-gradient-to-br from-bloomberg-accent to-blue-600 rounded-lg flex items-center justify-center">
              <span className="text-white font-bold text-lg">G</span>
            </div>
            <div>
              <h1 className="text-xl font-bold text-bloomberg-text">GIM</h1>
              <p className="text-xs text-bloomberg-text-muted">Global-20 Index Monitor</p>
            </div>
          </div>
        </div>
        
        <div className="flex items-center gap-6">
          <div className="text-right">
            <p className="text-xs text-bloomberg-text-muted">Last Update</p>
            <p className="font-mono text-sm text-bloomberg-text">{formattedTime}</p>
          </div>
          
          <div className="flex items-center gap-2">
            {isConnected ? (
              <>
                <div className="status-dot connected"></div>
                <SignalIcon className="w-5 h-5 text-bloomberg-success" />
                <span className="text-sm text-bloomberg-success">Live</span>
              </>
            ) : (
              <>
                <div className="status-dot disconnected"></div>
                <SignalSlashIcon className="w-5 h-5 text-bloomberg-danger" />
                <span className="text-sm text-bloomberg-danger">Disconnected</span>
              </>
            )}
          </div>
        </div>
      </div>
    </header>
  );
}
