import { api } from "./client";

export type Health = {
  status: "ok" | "degraded";
  uptime_sec: number;
  time: string;
  database: {
    ok: boolean;
    latency_ms: number;
    version?: string;
    pg_trgm: boolean;
    error?: string;
  };
};

export const getHealth = () => api<Health>("/health");
