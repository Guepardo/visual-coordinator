import { useEffect, useRef, useState } from 'react';
import { useQueryClient } from '@tanstack/react-query';
import { documentRevisionEventSchema, type PlanDocument } from '@visual-coordinator/contracts';
import { planDocumentEventsUrl } from '../services/plans';
import { plansKeys } from './usePlans';

export interface PlanDocumentEventsOptions {
  /** When false, no stream is opened and polling should be used instead. */
  enabled?: boolean;
  /** Called after a newer revision is detected and the document query is invalidated. */
  onRevision?: (revision: number) => void;
}

export interface PlanDocumentEventsResult {
  /** True while the EventSource connection is open for the current plan. */
  connected: boolean;
  /** False when the runtime has no EventSource implementation (tests/SSR). */
  supported: boolean;
  /** True when the caller should keep polling the document query as fallback. */
  fallbackPolling: boolean;
  /** Last revision observed from SSE for the current plan. */
  lastRevision: number | null;
}

interface StreamState {
  planId: string | null;
  connected: boolean;
  lastRevision: number | null;
}

const idleStreamState: StreamState = {
  planId: null,
  connected: false,
  lastRevision: null,
};

function hasEventSource(): boolean {
  return typeof EventSource !== 'undefined';
}

export function usePlanDocumentEvents(
  planId: string | undefined,
  options: PlanDocumentEventsOptions = {},
): PlanDocumentEventsResult {
  const { enabled = true, onRevision } = options;
  const queryClient = useQueryClient();
  const [streamState, setStreamState] = useState<StreamState>(idleStreamState);
  const supported = hasEventSource();
  const isActive = Boolean(planId) && enabled;
  const lastSeenRevisionRef = useRef<number | null>(null);
  const onRevisionRef = useRef(onRevision);

  useEffect(() => {
    onRevisionRef.current = onRevision;
  }, [onRevision]);

  useEffect(() => {
    lastSeenRevisionRef.current = null;
    setStreamState({ planId: planId ?? null, connected: false, lastRevision: null });

    if (!planId || !enabled || typeof EventSource === 'undefined') {
      return undefined;
    }

    const source = new EventSource(planDocumentEventsUrl(planId));
    let disposed = false;

    source.onopen = () => {
      if (disposed) return;
      setStreamState((previous) =>
        previous.planId === planId ? { ...previous, connected: true } : previous,
      );
    };

    source.onmessage = (event) => {
      if (disposed) return;
      let raw: unknown;
      try {
        raw = JSON.parse(event.data);
      } catch {
        return;
      }
      const parsed = documentRevisionEventSchema.safeParse(raw);
      if (!parsed.success) return;

      const revision = parsed.data.revision;
      const lastSeen = lastSeenRevisionRef.current;
      if (lastSeen !== null && revision <= lastSeen) return;

      const currentRevision = queryClient.getQueryData<PlanDocument>(
        plansKeys.document(planId),
      )?.revision;
      lastSeenRevisionRef.current = revision;
      setStreamState((previous) =>
        previous.planId === planId ? { ...previous, lastRevision: revision } : previous,
      );

      if (currentRevision !== undefined && revision <= currentRevision) return;

      void queryClient.invalidateQueries({ queryKey: plansKeys.document(planId) });
      onRevisionRef.current?.(revision);
    };

    source.onerror = () => {
      if (disposed) return;
      setStreamState((previous) =>
        previous.planId === planId ? { ...previous, connected: false } : previous,
      );
    };

    return () => {
      disposed = true;
      source.onopen = null;
      source.onmessage = null;
      source.onerror = null;
      source.close();
    };
  }, [enabled, planId, queryClient]);

  const samePlan = streamState.planId === (planId ?? null);
  const connected = isActive && samePlan && streamState.connected;
  const fallbackPolling = isActive && (!supported || !connected);

  return {
    connected,
    supported,
    fallbackPolling,
    lastRevision: samePlan ? streamState.lastRevision : null,
  };
}
