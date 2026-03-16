export interface MediaItem {
  file: File;
  previewUrl: string;
  id: string;
}

export interface TweetInput {
  text: string;
  community: string | null;
  categories: string[];
  audience: string;
  media: MediaItem[];
}
