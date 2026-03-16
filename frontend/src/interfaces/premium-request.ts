export interface PremiumRequest {
  id: string;
  userId: string;
  status: "pending" | "approved" | "rejected";
  username: string;
  photoUrl: string;
  reason: string;
}
