import { getContext, onDestroy, setContext } from "svelte";
import type { Toast } from "../../interfaces/toast";

type ToastProps = {
  title: string;
  type: "notification" | "success" | "warning" | "error";
  message: string;
  duration?: number;
};

export class ToastState {
  toasts = $state<Toast[]>([]);
  toastTimeoutMap = new Map<string, number>();

  constructor() {
    onDestroy(() => {
      for (const timeout of this.toastTimeoutMap.values()) {
        clearTimeout(timeout);
      }
      this.toastTimeoutMap.clear();
    });
  }

  add({ title, type, message, duration = 3000 }: ToastProps) {
    const id = crypto.randomUUID();

    this.toasts.push({
      id,
      title,
      type,
      message,
    });

    this.toastTimeoutMap.set(
      id,
      setTimeout(() => {
        this.remove(id);
      }, duration)
    );
  }

  remove(id: string) {
    const timeout = this.toastTimeoutMap.get(id);
    if (timeout) {
      clearTimeout(timeout);
      this.toastTimeoutMap.delete(id);
    }
    this.toasts = this.toasts.filter((toast) => toast.id !== id);
  }
}

const TOAST_KEY = Symbol("TOAST");

export function setToastState() {
  return setContext(TOAST_KEY, new ToastState());
}

export function getToastState() {
  return getContext<ReturnType<typeof setToastState>>(TOAST_KEY);
}
