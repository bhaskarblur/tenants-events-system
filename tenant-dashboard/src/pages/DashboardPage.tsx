import { useState, useEffect, useCallback } from 'react';
import Layout from '../components/Layout';
import EventCard from '../components/EventCard';
import { useAuth } from '../context/AuthContext';
import apiClient from '../api/client';
import type { Event, WebSocketMessage, WebSocketResponse } from '../types';

const DashboardPage: React.FC = () => {
  const { session } = useAuth();
  const [events, setEvents] = useState<Event[]>([]);
  const [filter, setFilter] = useState('');
  const [dateFilter, setDateFilter] = useState<string>('all');
  // eslint-disable-next-line @typescript-eslint/no-unused-vars
  const [newEventsCount, setNewEventsCount] = useState(0);
  // eslint-disable-next-line @typescript-eslint/no-unused-vars
  const [showNewEventsNotification, setShowNewEventsNotification] = useState(false);
  const [loading, setLoading] = useState(false);
  const [nextCursor, setNextCursor] = useState<string | null>(null);
  const [isLoadingMore, setIsLoadingMore] = useState(false);

  useEffect(() => {
    document.title = 'Dashboard - Virallens';
  }, []);

  // Fetch events from backend with search
  const fetchEvents = useCallback(async (cursor?: string) => {
    if (!session?.apiKey) return;
    
    const isLoadMore = !!cursor;
    if (isLoadMore) {
      setIsLoadingMore(true);
    } else {
      setLoading(true);
    }
    
    try {
      const params: any = { limit: 50 };
      if (filter) params.search = filter;
      if (cursor) params.cursor = cursor;
      
      const response = await apiClient.get('/events', { params });
      const newEvents = response.data.events || [];
      
      setEvents((prev) => isLoadMore ? [...prev, ...newEvents] : newEvents);
      setNextCursor(response.data.next_cursor || null);
    } catch (error) {
      console.error('Error fetching events:', error);
    } finally {
      if (isLoadMore) {
        setIsLoadingMore(false);
      } else {
        setLoading(false);
      }
    }
  }, [session?.apiKey, filter]);

  // Initial load and search debounce
  useEffect(() => {
    const timer = setTimeout(() => {
      setNextCursor(null); // Reset pagination when search/filter changes
      fetchEvents();
    }, 300);
    
    return () => clearTimeout(timer);
  }, [fetchEvents]);

  useEffect(() => {
    if (!session?.apiKey) return;

    let ws: WebSocket | null = null;
    let pollInterval: ReturnType<typeof setInterval> | null = null;
    let isMounted = true;

    // Connect to WebSocket with API key in URL
    const wsUrl = `ws://localhost:8080/api/v1/ws?api_key=${encodeURIComponent(session.apiKey)}`;
    ws = new WebSocket(wsUrl);

    ws.onopen = () => {
      if (!isMounted || !ws) return;
      console.log('[WS] Connection established');

      // Request unseen events immediately on connection
      ws.send(JSON.stringify({
        type: 'get_unseen',
        data: { limit: 50 }
      } as WebSocketMessage));

      // Poll for unseen events every 10 seconds
      pollInterval = setInterval(() => {
        if (ws && ws.readyState === WebSocket.OPEN) {
          ws.send(JSON.stringify({
            type: 'get_unseen',
            data: { limit: 50 }
          } as WebSocketMessage));
        }
      }, 10000);
    };

    ws.onmessage = (event) => {
      if (!isMounted) return;
      try {
        const response: WebSocketResponse = JSON.parse(event.data);
        
        // Handle batched events (both from polling and real-time push)
        if (response.type === 'events' && response.events && response.events.length > 0) {
          const newEvents = response.events;
          let addedCount = 0;
          setEvents((prev) => {
            // Add new events at the top, avoiding duplicates
            const existingIds = new Set(prev.map(e => e.id));
            const uniqueNewEvents = newEvents.filter((e: Event) => !existingIds.has(e.id));
            addedCount = uniqueNewEvents.length;
            return [...uniqueNewEvents, ...prev];
          });
          setNewEventsCount((prev) => prev + addedCount);
          setShowNewEventsNotification(true);
          console.log(`[WS] Received batch of ${newEvents.length} events, added ${addedCount} new`);
        } else if (response.type === 'error') {
          console.error('[WS] Error from server:', response.error);
        }
      } catch (error) {
        console.error('[WS] Error parsing message:', error);
      }
    };

    ws.onerror = (error) => {
      if (!isMounted) return;
      console.error('[WS] Connection error:', error);
    };

    ws.onclose = () => {
      if (!isMounted) return;
      console.log('[WS] Connection closed');
      if (pollInterval) {
        clearInterval(pollInterval);
      }
    };

    return () => {
      isMounted = false;
      if (pollInterval) {
        clearInterval(pollInterval);
      }
      if (ws && ws.readyState === WebSocket.OPEN) {
        ws.close();
      }
    };
  }, [session?.apiKey]);

  const handleShowNewEvents = () => {
    setShowNewEventsNotification(false);
    setNewEventsCount(0);
    window.scrollTo({ top: 0, behavior: 'smooth' });
  };

  const loadMoreEvents = useCallback(() => {
    if (!nextCursor || isLoadingMore) return;
    fetchEvents(nextCursor);
  }, [nextCursor, isLoadingMore, fetchEvents]);

  const filteredEvents = events.filter(event => {
    if (dateFilter === 'all') return true;
    
    const eventDate = new Date(event.created_at);
    const now = new Date();
    const hourAgo = new Date(now.getTime() - 60 * 60 * 1000);
    const dayAgo = new Date(now.getTime() - 24 * 60 * 60 * 1000);
    const weekAgo = new Date(now.getTime() - 7 * 24 * 60 * 60 * 1000);
    
    switch (dateFilter) {
      case '1h': return eventDate >= hourAgo;
      case '24h': return eventDate >= dayAgo;
      case '7d': return eventDate >= weekAgo;
      default: return true;
    }
  });

  return (
    <Layout>
      <div className="space-y-6 animate-fade-in">
        {/* Header */}
        <div>
          <h1 className="text-3xl font-heading font-bold text-gray-900 mb-2">
            Event Dashboard
          </h1>
          <p className="text-gray-600">
            Welcome back, <span className="font-semibold text-blue-600">{session?.tenant.name}</span>
          </p>
        </div>

        {/* Filters */}
        <div className="flex flex-col sm:flex-row gap-4">
          <div className="flex-1">
            <input
              type="text"
              placeholder="Search events (full-text search across all fields)..."
              value={filter}
              onChange={(e) => setFilter(e.target.value)}
              className="w-full px-4 py-3 bg-white border border-gray-300 rounded-xl focus:outline-none focus:ring-2 focus:ring-blue-500 focus:border-transparent transition-all duration-200"
            />
          </div>
          <div className="flex items-center gap-3">
            <select
              value={dateFilter}
              onChange={(e) => setDateFilter(e.target.value)}
              className="px-4 py-3 bg-white border border-gray-300 rounded-xl focus:outline-none focus:ring-2 focus:ring-blue-500 focus:border-transparent transition-all duration-200 font-medium text-gray-700"
            >
              <option value="all">All Time</option>
              <option value="1h">Last Hour</option>
              <option value="24h">Last 24 Hours</option>
              <option value="7d">Last 7 Days</option>
            </select>
          </div>
        </div>
        {dateFilter !== 'all' && (() => {
          const getDateFilterLabel = () => {
            if (dateFilter === '1h') return 'Last Hour';
            if (dateFilter === '24h') return 'Last 24 Hours';
            return 'Last 7 Days';
          };
          return (
            <div className="flex items-center gap-2 px-4">
              <span className="text-sm text-gray-600">Filter applied:</span>
              <span className="px-3 py-1 bg-blue-100 text-blue-800 rounded-full text-xs font-semibold">
                {getDateFilterLabel()}
              </span>
              <button
                onClick={() => setDateFilter('all')}
                className="text-xs text-gray-500 hover:text-gray-700 underline"
              >
                Clear
              </button>
            </div>
          );
        })()}

        {/* Events List */}
        <div className="bg-gray-50 rounded-2xl border border-gray-200 overflow-hidden">
          <div className="p-6 border-b border-gray-200 bg-white">
            <h2 className="text-xl font-heading font-bold text-gray-900">
              Recent Events {filteredEvents.length > 0 && `(${filteredEvents.length})`}
            </h2>
            {loading && (
              <p className="text-sm text-gray-500 mt-1">Loading events...</p>
            )}
          </div>

          {filteredEvents.length === 0 ? (
            <div className="p-12 text-center bg-white">
              <div className="w-24 h-24 mx-auto mb-4 bg-gradient-to-br from-blue-100 to-purple-100 rounded-full flex items-center justify-center text-5xl">
                📭
              </div>
              <h3 className="text-lg font-semibold text-gray-900 mb-2">No Events Yet</h3>
              <p className="text-gray-600">
                Waiting for events to stream in real-time...
              </p>
            </div>
          ) : (
            <>
              <div className="divide-y divide-gray-200 max-h-[600px] overflow-y-auto bg-white">
                {filteredEvents.map((event, index) => (
                  <EventCard key={event.id} event={event} index={index} />
                ))}
              </div>
              {nextCursor && (
                <div className="p-6 text-center bg-white border-t border-gray-200">
                  <button
                    onClick={loadMoreEvents}
                    disabled={isLoadingMore}
                    className="px-6 py-2.5 bg-blue-600 text-white font-medium rounded-lg hover:bg-blue-700 disabled:opacity-50 disabled:cursor-not-allowed transition-colors duration-200"
                  >
                    {isLoadingMore ? 'Loading more events...' : 'Load More Events'}
                  </button>
                </div>
              )}
            </>
          )}
        </div>
      </div>
    </Layout>
  );
};

export default DashboardPage;
