export interface Toast {
  id: string;
  type: "success" | "warning" | "error" | "notification";
  title: string;
  message: string;
}
