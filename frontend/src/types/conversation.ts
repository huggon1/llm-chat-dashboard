export interface ConversationSummary {
  id: number;
  externalId: string;
  title: string;
  createdAt: string;
  updatedAt: string;
  messageCount: number;
  modelSlug: string | null;
  platformName: string;
  platformDisplayName: string;
}

export interface Message {
  id: number;
  externalId: string | null;
  role: "system" | "user" | "assistant" | "tool";
  content: string;
  modelSlug: string | null;
  createdAt: string | null;
  sortOrder: number;
  tokenEstimate: number | null;
}

export interface ConversationDetail extends ConversationSummary {
  messages: Message[];
}

export interface PaginatedResponse<T> {
  data: T[];
  total: number;
  page: number;
  perPage: number;
  totalPages: number;
}

export interface ConversationFilters {
  query?: string;
  platform?: string;
  model?: string;
  role?: string;
  from?: string;
  to?: string;
  minMessages?: number;
}
