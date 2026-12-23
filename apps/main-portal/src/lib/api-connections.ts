import { subscribe, unsubscribe } from "node:diagnostics_channel";
import { Agent, ClientRequest } from "node:http";

// Next's rewrite proxy owns its own pool. Its 95 s proxyTimeout covers active
// requests only. Retire free connections well before the Go API's 60 s FIN.
export function limitIdleApiConnections(origin: string, idleMs = 15_000) {
  const target = new URL(origin);
  const port = Number(target.port || (target.protocol === "https:" ? 443 : 80));
  function onResponse(event: unknown) {
    if (!event || typeof event !== "object" || !("request" in event)) return;
    const request = event.request;
    if (!(request instanceof ClientRequest) || request.protocol !== target.protocol ||
        request.host !== target.hostname || !request.path.startsWith("/main-portal/api/")) return;
    const { socket } = request;
    const agent = "agent" in request ? request.agent : undefined;
    if (!socket || socket.remotePort !== port || !(agent instanceof Agent)) return;

    // Node emits request 'close' just before releasing the socket. Wait for
    // that handoff and skip sockets already reused by a queued request.
    request.once("close", () => queueMicrotask(() => {
      if (socket.destroyed || (socket.timeout && socket.timeout <= idleMs)) return;
      if (Object.values(agent.freeSockets).some(pool => pool?.includes(socket))) {
        // The agent closes a timed-out free socket. On reuse the proxy sets
        // the request timeout again, including for streaming exports.
        socket.setTimeout(idleMs);
      }
    }));
  }

  subscribe("http.client.response.finish", onResponse);
  return () => unsubscribe("http.client.response.finish", onResponse);
}
