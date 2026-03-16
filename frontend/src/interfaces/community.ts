export interface Community {
  id: string;
  name: string;
  logoUrl: string;
  bannerUrl: string;
  description: string;
  rules: string;
  category: string;
}

export interface CommunityRequest {
  id: string;
  name: string;
  logo_url: string;
  banner_url: string;
  description: string;
  rules: string;
  category: string;
  status: string;
}
