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
