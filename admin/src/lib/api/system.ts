import { api } from "./client";

export interface RuntimeStatus {
  scheduled_publishing: {
    enabled: boolean;
    poll_interval: string;
    status: string;
  };
  scheduled_flows: {
    enabled: boolean;
    poll_interval: string;
    status: string;
  };
  scheduled_newsletters: {
    enabled: boolean;
    poll_interval: string;
    status: string;
  };
}

export const systemApi = {
  runtime: () => api.get<{ runtime: RuntimeStatus }>("/runtime"),
};
