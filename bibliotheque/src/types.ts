export interface Resource {
  id: number;
  title: string;
  description: string;
  author: string;
  type: 'book' | 'exam' | 'course' | 'other';
  subject: string;
  level: string;
  year: number;
  file_url: string;
  uploader_id: number;
  created_at: string;
}

export interface Subject {
  id: string;
  name: string;
  icon: string;
}

export interface ResourcePage {
  items: Resource[];
  total: number;
  limit: number;
  offset: number;
}
