import { api } from "./client";

export interface AnalyticsSummaryCard {
  label: string;
  value: number;
  change: number;
  trend_up: boolean;
}

export interface AnalyticsTimeseriesPoint {
  bucket_start: string;
  label: string;
  page_views: number;
  unique_visitors: number;
}

export interface AnalyticsTopContentItem {
  entry_id?: string;
  collection?: string;
  collection_label?: string;
  title: string;
  path: string;
  views: number;
  visitor_count: number;
}

export interface AnalyticsBreakdownItem {
  label: string;
  value: number;
  percentage: number;
}

export interface AnalyticsOverview {
  period: string;
  summary_cards: AnalyticsSummaryCard[];
  timeseries: AnalyticsTimeseriesPoint[];
  top_content: AnalyticsTopContentItem[];
  referrers: AnalyticsBreakdownItem[];
  devices: AnalyticsBreakdownItem[];
  browsers: AnalyticsBreakdownItem[];
}

export const analyticsApi = {
  overview: (space: string, period = "7d") =>
    api.get<{ overview: AnalyticsOverview }>(
      `/spaces/${space}/analytics?period=${encodeURIComponent(period)}`,
    ),
};
