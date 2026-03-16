export interface MiniProfile {
  id: string;
  username: string;
  name: string;
  avatar_url: string;
  is_verified: boolean;
}

export interface ThreadMedia {
  id: string;
  url: string;
  media_type: "image" | "video";
}

export interface ThreadData {
  id: string;
  author: MiniProfile;
  createdAt: number;
  content: string;
  media: ThreadMedia[];
  category: string[];
  communityName?: string | null;
  repostedBy?: string | null;
  replyingTo?: string | null;
  isPinned: boolean;
  isInitiallyLiked: boolean;
  likeCount: number;
  bookmarkCount: number;
  isInitiallyBookmarked: boolean;
  repostCount: number;
  isInitiallyReposted: boolean;
}
