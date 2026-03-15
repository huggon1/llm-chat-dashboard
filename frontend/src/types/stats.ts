export interface DashboardFilters {
  query?: string;
  platform?: string;
  model?: string;
  role?: string;
  from?: string;
  to?: string;
  minMessages?: number;
}

export interface StatsOverview {
  totalConversations: number;
  totalMessages: number;
  totalPlatforms: number;
  earliest: string | null;
  latest: string | null;
}

export interface UsagePoint {
  date: string;
  conversations: number;
  messages: number;
}

export interface ModelStat {
  model: string;
  count: number;
}

export interface PlatformStat {
  platform: string;
  count: number;
}

export interface ActivityHour {
  hour: number;
  count: number;
}

export interface KeywordStat {
  keyword: string;
  count: number;
}

export interface StatHighlights {
  mostActiveConversationTitle: string;
  mostActiveConversationId: number;
  mostActiveConversationCount: number;
  topPlatform: string;
  topModel: string;
}
