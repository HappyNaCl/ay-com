export interface UserReport {
  id: string;
  reporterId: string;
  reporterUsername: string;
  userId: string;
  userUsername: string;
  reason: string;
  status: "pending" | "rejected" | "approved";
}
