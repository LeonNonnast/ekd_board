import { afterEach, expect, it, vi } from "vitest";
import { LiveStream } from "./stream";
class Source {
  static instances: Source[] = [];
  listeners = new Map<string, (event: unknown) => void>();
  close = vi.fn();
  onerror?: () => void;
  constructor(readonly url: string) {
    Source.instances.push(this);
  }
  addEventListener(type: string, handler: (event: unknown) => void) {
    this.listeners.set(type, handler);
  }
  emit(type: string, data: object) {
    this.listeners.get(type)?.({ data: JSON.stringify(data) });
  }
}
afterEach(() => {
  vi.unstubAllGlobals();
  vi.restoreAllMocks();
  vi.useRealTimers();
  Source.instances = [];
});
it("closes on hide, starts a new snapshot stream on show and fences late events", () => {
  vi.stubGlobal("EventSource", Source);
  let hidden = false;
  vi.spyOn(document, "hidden", "get").mockImplementation(() => hidden);
  const receive = vi.fn();
  const stream = new LiveStream("/v1/test", receive, vi.fn());
  const first = Source.instances[0]!;
  hidden = true;
  document.dispatchEvent(new Event("visibilitychange"));
  expect(first.close).toHaveBeenCalledOnce();
  first.emit("heartbeat", { type: "heartbeat", streamId: "1" });
  expect(receive).not.toHaveBeenCalled();
  hidden = false;
  document.dispatchEvent(new Event("visibilitychange"));
  const second = Source.instances[1]!;
  second.emit("heartbeat", { type: "heartbeat", streamId: "1" });
  second.emit("heartbeat", { type: "heartbeat", streamId: "1" });
  expect(receive).toHaveBeenCalledTimes(1);
  stream.close();
  expect(second.close).toHaveBeenCalledOnce();
  document.dispatchEvent(new Event("visibilitychange"));
  expect(Source.instances).toHaveLength(2);
});
it("backs off errors and stops reconnecting after access ends", () => {
  vi.useFakeTimers();
  vi.stubGlobal("EventSource", Source);
  vi.spyOn(document, "hidden", "get").mockReturnValue(false);
  const stream = new LiveStream("/v1/test", vi.fn(), vi.fn());
  Source.instances[0]!.onerror?.();
  vi.advanceTimersByTime(999);
  expect(Source.instances).toHaveLength(1);
  vi.advanceTimersByTime(1);
  expect(Source.instances).toHaveLength(2);
  Source.instances[1]!.onerror?.();
  vi.advanceTimersByTime(1999);
  expect(Source.instances).toHaveLength(2);
  vi.advanceTimersByTime(1);
  expect(Source.instances).toHaveLength(3);
  Source.instances[2]!.emit("status", {
    type: "status",
    streamId: "1",
    status: "session_ended",
  });
  document.dispatchEvent(new Event("visibilitychange"));
  vi.advanceTimersByTime(60000);
  expect(Source.instances).toHaveLength(3);
  stream.close();
});
