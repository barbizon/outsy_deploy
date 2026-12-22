import { api } from './person';

/** One thing for the team to look at. */
export interface Report {
  id: string;
  /** user: a person reported it; check: our word check found it; photo: a new photo to approve. */
  kind: 'user' | 'check' | 'photo';
  /** What the person chose, or what the word check found. */
  reason: string;
  urgent: boolean;
  reporter_name: string;
  spot_id: string | null;
  person_id: string | null;
  spot_title: string;
  person_name: string;
  content: string;
  photo_url: string;
  spot_held: boolean;
  person_locked: boolean;
  created_at: string;
  outcome: ReportAction | '';
  handled_by: string;
  handled_at: string | null;
}

export type ReportAction = 'dismiss' | 'remove_spot' | 'lock_person' | 'approve_photo' | 'reject_photo';

export interface SafetySettings {
  refuse_words: string;
  review_words: string;
  hide_after: number;
  alert_email: string;
  require_terms: boolean;
}

export async function listReports(state: 'open' | 'done', page = 1, pageSize = 20): Promise<{ reports: Report[]; total: number }> {
  const { data } = await api.get<{ data: Report[]; total: number }>('/reports', { params: { state, page, page_size: pageSize } });
  return { reports: data.data ?? [], total: data.total };
}

export async function resolveReport(id: string, action: ReportAction): Promise<void> {
  await api.post(`/reports/${id}/resolve`, { action });
}

export async function getSafetySettings(): Promise<SafetySettings> {
  const { data } = await api.get<SafetySettings>('/safety/settings');
  return data;
}

export async function saveSafetySettings(settings: SafetySettings): Promise<void> {
  await api.put('/safety/settings', settings);
}
