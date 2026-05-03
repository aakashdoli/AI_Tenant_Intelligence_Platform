// ──────────────────────────────────────────────────────────────
// Auth
// ──────────────────────────────────────────────────────────────
export interface User {
  id: string;
  email: string;
  name: string;
  role: string;
  tenant_id: string;
}

export interface AuthResponse {
  access_token: string;
  refresh_token: string;
  token_type: string;
  expires_in: number;
  user: User;
}

// ──────────────────────────────────────────────────────────────
// Chat
// ──────────────────────────────────────────────────────────────
export interface Citation {
  document_id: string;
  document_name: string;
  chunk_id: string;
  content: string;
  score: number;
  page_number?: number;
}

export interface Message {
  id: string;
  chat_id: string;
  role: "user" | "assistant" | "system";
  content: string;
  citations?: Citation[];
  tokens_used: number;
  latency_ms: number;
  model_used: string;
  created_at: string;
}

export interface Chat {
  id: string;
  tenant_id: string;
  user_id: string;
  title: string;
  created_at: string;
  updated_at: string;
}

export interface ChatListResponse {
  chats: Chat[];
  total_count: number;
  page: number;
  limit: number;
}

// ──────────────────────────────────────────────────────────────
// Documents
// ──────────────────────────────────────────────────────────────
export type DocumentStatus = "pending" | "processing" | "completed" | "failed";

export interface Document {
  id: string;
  tenant_id: string;
  uploaded_by: string;
  name: string;
  original_name: string;
  mime_type: string;
  size_bytes: number;
  status: DocumentStatus;
  chunk_count: number;
  error_msg?: string;
  created_at: string;
  updated_at: string;
}

export interface DocumentListResponse {
  documents: Document[];
  total_count: number;
  page: number;
  limit: number;
}

// ──────────────────────────────────────────────────────────────
// Analytics
// ──────────────────────────────────────────────────────────────
export interface Analytics {
  tenant_id: string;
  total_messages: number;
  total_tokens: number;
  total_documents: number;
}

// ──────────────────────────────────────────────────────────────
// API
// ──────────────────────────────────────────────────────────────
export interface ApiError {
  error: string;
}

export interface PaginationQuery {
  page?: number;
  limit?: number;
}
