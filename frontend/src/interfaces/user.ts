export interface User {
  id: string;
  provider: string;
  name: string;
  email: string;
  avatarUrl: string;
  isVerified: boolean;
  description: string;
  role: "admin" | "user";
  createdAt: Date;
  updatedAt: Date;
}
