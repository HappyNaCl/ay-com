export interface Profile {
  id: string;
  name: string;
  username: string;
  createdAt: number;
  dob: number;
  followerCount: number;
  followingCount: number;
  avatarUrl: string;
  bannerUrl: string;
  bio: string;
  email: string;
  isPrivate: boolean;
  isVerified: boolean;
  isFollowing: boolean;
}
