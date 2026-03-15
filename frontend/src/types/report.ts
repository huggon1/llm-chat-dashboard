export interface ReportFilters {
  query: string;
  platform: string;
  model: string;
  role: string;
  from: string;
  to: string;
  minMessages: number;
}

export interface ReportMetrics {
  totalConversations: number;
  totalMessages: number;
  averageMessagesPerConversation: number;
  totalPlatforms: number;
  topPlatform: string;
  topPlatformCount: number;
  topModel: string;
  topModelCount: number;
  topKeyword: string;
  topKeywordCount: number;
}

export interface ReportComparison {
  previousFromDate: string;
  previousToDate: string;
  previousConversations: number;
  previousMessages: number;
  conversationDelta: number;
  messageDelta: number;
}

export interface ReportEvidence {
  conversationId: number;
  title: string;
  platform: string;
  model: string;
  messageCount: number;
  lastActivity: string;
  why: string;
}

export interface AnalysisReport {
  id: number;
  title: string;
  periodType: string;
  fromDate: string;
  toDate: string;
  platformScope: string;
  summary: string;
  blockers: string;
  recommendations: string;
  promptTemplates: string;
  backgroundPresets: string;
  markdown: string;
  filters: ReportFilters;
  metrics: ReportMetrics;
  comparison: ReportComparison;
  evidence: ReportEvidence[];
  version: number;
  createdAt: string;
  updatedAt: string;
}

export interface GenerateReportRequest {
  periodType: string;
  from: string;
  to: string;
  query: string;
  platform: string;
  model: string;
  role: string;
  minMessages: number;
}
