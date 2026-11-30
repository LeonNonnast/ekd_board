import { onMounted, onUnmounted, ref } from "vue";
// Connectivity is a browser hint, never proof that EKD is reachable.
export function useConnectivity(reconnect?: () => void) {
  const offline = ref(!navigator.onLine);
  const update = () => {
    const wasOffline = offline.value;
    offline.value = !navigator.onLine;
    if (wasOffline && !offline.value) reconnect?.();
  };
  onMounted(() => {
    window.addEventListener("online", update);
    window.addEventListener("offline", update);
    update();
  });
  onUnmounted(() => {
    window.removeEventListener("online", update);
    window.removeEventListener("offline", update);
  });
  return offline;
}
