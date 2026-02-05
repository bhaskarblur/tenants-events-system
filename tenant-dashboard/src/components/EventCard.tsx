import type { Event } from '../types';

interface EventCardProps {
  event: Event;
  index: number;
}

const EventCard: React.FC<EventCardProps> = ({ event, index }) => {
  const formatDate = (dateString: string) => {
    const date = new Date(dateString);
    const options: Intl.DateTimeFormatOptions = {
      day: 'numeric',
      month: 'short',
      year: 'numeric',
      hour: '2-digit',
      minute: '2-digit',
      hour12: true,
    };
    return date.toLocaleString('en-US', options);
  };

  const formatMetadata = (metadata: Record<string, any>) => {
    return Object.entries(metadata)
      .filter(([key]) => key !== 'user_id') // We show user_id separately
      .slice(0, 5); // Show first 5 metadata fields
  };

  return (
    <div
      className={`p-6 transition-colors duration-150 animate-fade-in ${
        event.seen === false 
          ? 'bg-blue-50 hover:bg-blue-100 border-l-4 border-l-blue-500' 
          : 'bg-white hover:bg-gray-50'
      }`}
      style={{ animationDelay: `${index * 50}ms` }}
    >
      <div className="flex items-start justify-between">
        <div className="flex-1">
          {/* Event Type Header */}
          <div className="flex items-center gap-3 mb-3">
            <div className="w-10 h-10 bg-gradient-to-br from-blue-500 to-purple-600 rounded-lg flex items-center justify-center text-white text-sm font-bold">
              {event.event_type.split('.')[0].charAt(0).toUpperCase()}
            </div>
            <div className="flex-1">
              <h3 className="font-semibold text-gray-900 text-lg">
                {event.event_type}
              </h3>
              <p className="text-xs text-gray-500">
                ID: {event.id}...
              </p>
            </div>
            {!event.seen && (
              <span className="px-3 py-1 bg-blue-600 text-white rounded-full text-xs font-semibold">
                NEW
              </span>
            )}
          </div>
          
          {/* AI Summary */}
          {event.summary && (
            <div className="mb-4 p-3 bg-gray-50 rounded-lg border border-gray-200">
              <p className="text-sm text-gray-500 font-medium mb-1">📝 AI Summary</p>
              <p className="text-gray-900 leading-relaxed">
                {event.summary}
              </p>
            </div>
          )}
          
          {/* Metadata Details */}
          <div className="grid grid-cols-2 gap-3 mb-3">
            {formatMetadata(event.metadata).map(([key, value]) => (
              <div key={key} className="flex flex-col">
                <span className="text-xs text-gray-500 font-medium uppercase">
                  {key.replaceAll('_', ' ')}
                </span>
                <span className="text-sm text-gray-900 font-mono truncate">
                  {typeof value === 'object' ? JSON.stringify(value) : String(value)}
                </span>
              </div>
            ))}
          </div>

          {/* Timestamps and User */}
          <div className="flex flex-wrap gap-4 text-sm text-gray-600 pt-3 border-t border-gray-200">
            {event.metadata.user_id && (
              <div className="flex items-center gap-2">
                <span>👤</span>
                <span className="font-mono">{event.metadata.user_id}</span>
              </div>
            )}
            <div className="flex items-center gap-2">
              <span>📅</span>
              <span>{formatDate(event.timestamp)}</span>
            </div>
          </div>
        </div>
      </div>
    </div>
  );
};

export default EventCard;
