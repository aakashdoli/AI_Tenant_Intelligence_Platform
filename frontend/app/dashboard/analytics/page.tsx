"use client";

import { useState, useEffect } from "react";
import { MessageSquare, Zap, FileText, TrendingUp } from "lucide-react";
import toast from "react-hot-toast";
import { getApiClient, extractErrorMessage } from "@/services/api";
import type { Analytics } from "@/types";

interface StatCardProps {
  label: string;
  value: string | number;
  icon: React.ReactNode;
  description?: string;
}

function StatCard({ label, value, icon, description }: StatCardProps) {
  return (
    <div className="bg-white rounded-xl border border-gray-200 p-6">
      <div className="flex items-center justify-between mb-4">
        <span className="text-sm font-medium text-gray-500">{label}</span>
        <div className="w-9 h-9 rounded-lg bg-brand-50 flex items-center justify-center text-brand-600">
          {icon}
        </div>
      </div>
      <div className="text-3xl font-bold text-gray-900">{value.toLocaleString()}</div>
      {description && <p className="text-xs text-gray-400 mt-1">{description}</p>}
    </div>
  );
}

export default function AnalyticsPage() {
  const [analytics, setAnalytics] = useState<Analytics | null>(null);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    const fetch = async () => {
      try {
        const { data } = await getApiClient().get<Analytics>("/analytics");
        setAnalytics(data);
      } catch (err) {
        toast.error(extractErrorMessage(err));
      } finally {
        setLoading(false);
      }
    };
    fetch();
  }, []);

  if (loading) {
    return (
      <div className="p-8 max-w-5xl mx-auto">
        <div className="grid grid-cols-1 md:grid-cols-3 gap-6">
          {[1, 2, 3].map((i) => (
            <div key={i} className="bg-white rounded-xl border border-gray-200 p-6 animate-pulse h-32" />
          ))}
        </div>
      </div>
    );
  }

  return (
    <div className="p-8 max-w-5xl mx-auto">
      <div className="mb-8">
        <h1 className="text-2xl font-bold text-gray-900">Analytics</h1>
        <p className="text-sm text-gray-500 mt-1">Platform usage metrics for your tenant</p>
      </div>

      {analytics && (
        <div className="grid grid-cols-1 md:grid-cols-3 gap-6">
          <StatCard
            label="Total Messages"
            value={analytics.total_messages}
            icon={<MessageSquare className="w-5 h-5" />}
            description="AI chat interactions"
          />
          <StatCard
            label="Tokens Used"
            value={analytics.total_tokens.toLocaleString()}
            icon={<Zap className="w-5 h-5" />}
            description="LLM tokens consumed"
          />
          <StatCard
            label="Documents"
            value={analytics.total_documents}
            icon={<FileText className="w-5 h-5" />}
            description="In knowledge base"
          />
        </div>
      )}

      <div className="mt-8 bg-white rounded-xl border border-gray-200 p-6">
        <div className="flex items-center gap-3 mb-4">
          <TrendingUp className="w-5 h-5 text-brand-600" />
          <h2 className="font-semibold text-gray-900">Coming in Phase 5</h2>
        </div>
        <p className="text-sm text-gray-500">
          Detailed time-series charts, query latency distributions, retrieval quality metrics,
          token cost breakdowns, and hallucination evaluation scores will be available in Phase 5 — Observability.
        </p>
      </div>
    </div>
  );
}
