import type { components } from "../api/gen/schema";
export type LiveEvent = components["schemas"]["LiveEvent"];
export type Snapshot = Extract<LiveEvent, { type: "snapshot" | "update" }>;
// One owner per mounted view. EventSource sends the same-origin HttpOnly cookie;
// neither readings nor credentials enter storage or the shared query cache.
export class LiveStream {
  private source?: EventSource;
  private timer?: ReturnType<typeof setTimeout>;
  private failures = 0;
  private stopped = false;
  private last = 0n;
  private terminal = false;
  constructor(
    private url: string,
    private receive: (event: LiveEvent) => void,
    private failed: (failures: number) => void,
  ) {
    document.addEventListener("visibilitychange", this.visibility);
    window.addEventListener("pagehide", this.hide);
    window.addEventListener("pageshow", this.visibility);
    window.addEventListener("online", this.visibility);
    window.addEventListener("offline", this.hide);
    this.visibility();
  }
  private hide = () => {
    clearTimeout(this.timer);
    this.source?.close();
    this.source = undefined;
  };
  private visibility = () => {
    this.hide();
    if (!document.hidden && navigator.onLine && !this.stopped && !this.terminal)
      this.connect();
  };
  private connect() {
    this.last = 0n;
    const source = new EventSource(this.url);
    this.source = source;
    for (const type of ["snapshot", "update", "status", "heartbeat"])
      source.addEventListener(type, (message) => {
        if (this.source !== source) return;
        try {
          const event = JSON.parse(
            (message as MessageEvent<string>).data,
          ) as LiveEvent;
          if (event.type !== type || !/^[0-9]+$/.test(event.streamId)) return;
          const id = BigInt(event.streamId);
          if (id <= this.last) return;
          this.last = id;
          this.failures = 0;
          if (
            event.type === "status" &&
            ["session_ended", "scope_revoked"].includes(event.status)
          ) {
            this.terminal = true;
            this.hide();
          }
          this.receive(event);
        } catch {
          this.failed(this.failures);
        }
      });
    source.onerror = () => {
      if (this.source !== source) return;
      this.hide();
      this.failures++;
      this.failed(this.failures);
      if (
        !this.stopped &&
        !this.terminal &&
        !document.hidden &&
        navigator.onLine
      ) {
        const delay = Math.min(
          30000,
          1000 * 2 ** Math.min(this.failures - 1, 5),
        );
        this.timer = setTimeout(this.visibility, delay);
      }
    };
  }
  reconnect() {
    this.visibility();
  }
  close() {
    this.stopped = true;
    this.hide();
    document.removeEventListener("visibilitychange", this.visibility);
    window.removeEventListener("pagehide", this.hide);
    window.removeEventListener("pageshow", this.visibility);
    window.removeEventListener("online", this.visibility);
    window.removeEventListener("offline", this.hide);
  }
}
