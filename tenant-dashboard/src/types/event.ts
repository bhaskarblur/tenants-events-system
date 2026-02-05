// Event types matching backend models
export interface Event {
  id: string;
  tenant_id: string;
  event_type: string;
  timestamp: string; // ISO date string
  metadata: Record<string, any>;
  summary?: string;
  seen: boolean;
  created_at: string; // ISO date string
}

export interface EventsQueryParams {
  event_type?: string;
  search?: string;
  cursor?: string;
  limit?: number;
}

export interface EventsResponse {
  events: Event[];
  next_cursor?: string;
}

export interface WebSocketMessage {
  type: 'get_unseen' | 'ping' | 'new_event';
  data?: any;
}

export interface WebSocketResponse {
  type: 'events' | 'error' | 'pong' | 'new_event';
  events?: Event[];
  event?: Event;
  error?: string;
}
