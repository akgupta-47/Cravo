'use client';
import { useEffect, useRef, useState } from 'react';
import { ordersSocketURL } from '@/lib/api';
import type { OrderEvent } from '@/types/Order';

/**
 * Subscribes to one of the order service's websockets and calls onEvent for
 * every message. Reconnects with backoff; the cookie authenticates the handshake.
 */
export function useLiveFeed(path: string | null, onEvent: (e: OrderEvent) => void) {
  const [connected, setConnected] = useState(false);
  const handler = useRef(onEvent);
  handler.current = onEvent;

  useEffect(() => {
    if (!path) return;
    let ws: WebSocket | null = null;
    let stopped = false;
    let retry = 0;
    let timer: ReturnType<typeof setTimeout>;

    const open = () => {
      ws = new WebSocket(ordersSocketURL(path));
      ws.onopen = () => {
        retry = 0;
        setConnected(true);
      };
      ws.onmessage = (msg) => {
        try {
          handler.current(JSON.parse(msg.data));
        } catch {
          /* ignore malformed frames */
        }
      };
      ws.onclose = () => {
        setConnected(false);
        if (stopped) return;
        retry = Math.min(retry + 1, 5);
        timer = setTimeout(open, 500 * 2 ** retry);
      };
    };
    open();

    return () => {
      stopped = true;
      clearTimeout(timer);
      ws?.close();
    };
  }, [path]);

  return connected;
}
