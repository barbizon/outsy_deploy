import axios from 'axios';
import type {
  PaginatedSpots,
  PaginatedSpotList,
  PaginatedPersonList,
  SpotListItem,
  SpotNearby,
  PersonListItem,
  SignalListItem,
  SignalAdminItem,
  SignalPersonItem,
  SignalHistoryItem,
  RatingListItem,
  FeedbackListItem,
  IDResponse,
  WorkingHours,
  PaginatedSignalHistory,
  PaginatedRatings,
  SpotRatingSummary,
  PaginatedFeedback,
  APIEnvelope,
  UserType,
  BusinessService,
  UserService,
  UserServiceInstance,
} from '../types';

export interface AdminUser {
  id: string;
  email: string;
  name: string;
  created_at: string;
}

export const api = axios.create({
  baseURL: (import.meta.env.VITE_API_URL || '') + '/v1',
  headers: { 'Content-Type': 'application/json' },
  withCredentials: true,
});

// Emit custom event on 401 so AuthContext can react; unwrap unified API envelope
api.interceptors.response.use(
  (res) => {
    const envelope = res.data as APIEnvelope<unknown>;
    if (envelope?.outsy_code) {
      console.debug('[outsy_code]', envelope.outsy_code);
    }
    if (envelope?.status === "error") {
      return Promise.reject(new Error(envelope?.error?.message ?? 'Unknown error'));
    }
    // For paginated responses (envelope has total), return structured object
    // For single-item responses, return the data directly
    if (envelope?.total !== undefined) {
      res.data = {
        data: envelope.data,
        total: envelope.total,
        page: envelope.page,
        pageSize: envelope.page_size,
      };
    } else {
      res.data = envelope?.data ?? null;
    }
    return res;
  },
  (err) => {
    if (err.response?.status === 401) {
      window.dispatchEvent(new Event('auth:unauthorized'));
    }
    const envelope = err.response?.data as APIEnvelope<unknown> | undefined;
    if (envelope?.error?.message) {
      err.message = envelope.error.message;
    }
    return Promise.reject(err);
  },
);

// --- Auth ---

export async function login(email: string, password: string): Promise<AdminUser> {
  const { data } = await api.post<AdminUser>('/auth/login', { email, password });
  return data;
}

export async function logout(): Promise<void> {
  await api.post('/auth/logout');
}

export async function getMe(): Promise<AdminUser> {
  const { data } = await api.get<AdminUser>('/auth/me');
  return data;
}

// --- Spots ---

/** state as the map sees spots: active = running now, upcoming = starts later, inactive = off, taken down or over. */
export async function listSpots(
  state: 'all' | 'active' | 'upcoming' | 'inactive' = 'all',
  page = 1,
  pageSize = 20,
  actingAs?: string,
): Promise<PaginatedSpotList> {
  const params: Record<string, string | number> = { page, page_size: pageSize };
  if (state !== 'all') {
    params.state = state;
  }
  if (actingAs) {
    params.acting_as = actingAs;
  }
  const { data } = await api.get<{ data: SpotListItem[]; total: number; page: number; pageSize: number }>('/spots', { params });
  return { spots: data.data, total: data.total, page: data.page, page_size: data.pageSize };
}

export async function updateSpot(id: string, name: string, phone: string, email: string, title: string, message: string, workingHours?: WorkingHours | null): Promise<void> {
  await api.put(`/spots/${id}`, { name, phone, email, title, message, working_hours: workingHours ?? undefined });
}

export async function updateSpotStatus(spotId: string, active: boolean): Promise<void> {
  await api.put(`/spots/${spotId}/status`, { active });
}

export async function updateSpotLocation(spotId: string, lat: number, lng: number): Promise<void> {
  await api.post(`/spots/${spotId}/location`, { lat, lng });
}

export async function deleteSpot(id: string): Promise<void> {
  await api.delete(`/spots/${id}`);
}

export async function bulkDeleteSpots(ids: string[]): Promise<void> {
  await api.post('/spots/bulk-delete', { ids });
}

export async function getNearbySpots(
  lat: number,
  lng: number,
  radius: number,
  active?: boolean | null,
  page = 1,
  pageSize = 20,
  actingAs?: string,
): Promise<PaginatedSpots> {
  const params: Record<string, string | number> = { lat, lng, radius, page, page_size: pageSize };
  if (active !== undefined && active !== null) {
    params.active = String(active);
  }
  if (actingAs) {
    params.acting_as = actingAs;
  }
  const { data } = await api.get<{ data: SpotNearby[]; total: number; page: number; pageSize: number }>('/spots/nearby', { params });
  return { spots: data.data, total: data.total, page: data.page, page_size: data.pageSize };
}

// --- Persons ---

export async function listPersons(page = 1, pageSize = 20): Promise<PaginatedPersonList> {
  const { data } = await api.get<{ data: PersonListItem[]; total: number; page: number; pageSize: number }>('/persons', {
    params: { page, page_size: pageSize },
  });
  return { persons: data.data, total: data.total, page: data.page, page_size: data.pageSize };
}

export async function updatePerson(id: string, name: string, phone: string, email: string, hidePhone?: boolean, hideEmail?: boolean, phoneProtected = false, userType = 0): Promise<void> {
  await api.put(`/persons/${id}`, { name, phone, email, hide_phone: hidePhone ?? true, hide_email: hideEmail ?? true, phone_protected: phoneProtected, user_type: userType });
}

export async function registerPerson(name: string, phone: string, email: string, hidePhone = true, hideEmail = true, phoneProtected = false, userType = 0): Promise<IDResponse> {
  const { data } = await api.post<IDResponse>('/persons/register', { name, phone, email, hide_phone: hidePhone, hide_email: hideEmail, phone_protected: phoneProtected, user_type: userType });
  return data;
}

export async function setPersonLocked(personId: string, locked: boolean): Promise<void> {
  await api.put(`/persons/${personId}/locked`, { locked });
}

export async function listUserTypes(): Promise<UserType[]> {
  const { data } = await api.get<any>('/persons/types');
  return Array.isArray(data) ? data : data?.data || [];
}

export async function createUserType(id: number, name: string, description: string, nameTranslated: Record<string, string>, descriptionTranslated: Record<string, string>, serviceIds: number[]): Promise<void> {
  await api.post('/persons/types', { id, name, description, name_translated: nameTranslated, description_translated: descriptionTranslated, service_ids: serviceIds });
}

export async function updateUserType(id: number, name: string, description: string, nameTranslated: Record<string, string>, descriptionTranslated: Record<string, string>, serviceIds: number[]): Promise<void> {
  await api.put(`/persons/types/${id}`, { name, description, name_translated: nameTranslated, description_translated: descriptionTranslated, service_ids: serviceIds });
}

// --- Business Services ---

export async function listBusinessServices(): Promise<BusinessService[]> {
  const { data } = await api.get<any>('/business/services');
  return Array.isArray(data) ? data : data?.data || [];
}

export async function createBusinessService(service: Partial<BusinessService>): Promise<void> {
  await api.post('/business/services', service);
}

export async function updateBusinessService(id: number, service: Partial<BusinessService>): Promise<void> {
  await api.put(`/business/services/${id}`, service);
}

export async function deleteBusinessService(id: number): Promise<void> {
  await api.delete(`/business/services/${id}`);
}

// --- User Services ---

export async function listUserServices(userId: string): Promise<UserService[]> {
  const { data } = await api.get<any>(`/business/users/${userId}/services`);
  if (Array.isArray(data)) return data;
  return data?.data || data?.services || [];
}

export async function updateUserService(userId: string, serviceId: number, config: any): Promise<void> {
  await api.put(`/business/users/${userId}/services/${serviceId}`, { config });
}

export async function uploadUserFile(userId: string, file: File): Promise<{ url: string }> {
  const formData = new FormData();
  formData.append('file', file);
  const { data } = await api.post<{ url: string }>(`/business/users/${userId}/upload`, formData, {
    headers: { 'Content-Type': 'multipart/form-data' },
  });
  return data;
}


// --- User Service Instances (Campaigns) ---
// The server keeps from/to as UTC "YYYY-MM-DDTHH:mm"; the forms work in the admin's local time.

const pad = (n: number) => n.toString().padStart(2, '0');
const utcToLocal = (v?: string) => {
  if (!v) return v;
  const d = new Date(`${v}Z`);
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}T${pad(d.getHours())}:${pad(d.getMinutes())}`;
};
const localToUtc = (v?: string) => (v ? new Date(v).toISOString().slice(0, 16) : v);
const datesToUtc = (i: Partial<UserServiceInstance>) => ({ ...i, from_date: localToUtc(i.from_date), to_date: localToUtc(i.to_date) });

export async function listUserServiceInstances(userId: string): Promise<UserServiceInstance[]> {
  const { data } = await api.get<any>(`/business/users/${userId}/instances`);
  const list: UserServiceInstance[] = Array.isArray(data) ? data : data?.data || data?.instances || [];
  return list.map((i) => ({ ...i, from_date: utcToLocal(i.from_date)!, to_date: utcToLocal(i.to_date)! }));
}

export async function createUserServiceInstance(userId: string, instance: Partial<UserServiceInstance>): Promise<IDResponse> {
  const { data } = await api.post<IDResponse>(`/business/users/${userId}/instances`, datesToUtc(instance));
  return data;
}

export async function updateUserServiceInstance(userId: string, instanceId: string, instance: Partial<UserServiceInstance>): Promise<void> {
  await api.put(`/business/users/${userId}/instances/${instanceId}`, datesToUtc(instance));
}

export async function deleteUserServiceInstance(userId: string, instanceId: string): Promise<void> {
  await api.delete(`/business/users/${userId}/instances/${instanceId}`);
}

export async function getSignalsForSpot(spotId: string): Promise<SignalListItem[]> {
  const { data } = await api.get<SignalListItem[]>(`/spots/${spotId}/signals`);
  return data ?? [];
}

/** Pulses, newest first: of one spot, or of the spots in a state (active = running now, inactive = ended or off). */
export async function listPulses(spotId: string | null, state: 'active' | 'upcoming' | 'inactive', page = 1, pageSize = 20): Promise<{ pulses: SignalAdminItem[]; total: number }> {
  const params: Record<string, string | number> = { page, page_size: pageSize };
  if (spotId) params.spot_id = spotId;
  else params.state = state;
  const { data } = await api.get<{ data: SignalAdminItem[] | null; total: number }>('/signals', { params });
  return { pulses: data.data ?? [], total: data.total };
}

/** Takes a person's pulse off a spot. */
export async function deletePulse(id: string): Promise<void> {
  await api.delete(`/signals/${id}`);
}

/** Spots whose title contains the text. */
export async function findSpots(q: string): Promise<SpotListItem[]> {
  const { data } = await api.get<{ data: SpotListItem[] | null }>('/spots', { params: { q, page: 1, page_size: 20 } });
  return data.data ?? [];
}

export async function getSignalsForPerson(personId: string): Promise<SignalPersonItem[]> {
  const { data } = await api.get<SignalPersonItem[]>(`/persons/${personId}/signals`);
  return data ?? [];
}

// --- Signal History ---

export async function moveSignalsToHistory(): Promise<{ moved: number }> {
  const { data } = await api.post<{ moved: number }>('/signals/history/move');
  return data;
}

export async function cleanHistory(olderThanDays = 30): Promise<{ deleted: number; older_than_days: number; export_url?: string }> {
  const { data } = await api.delete<{ deleted: number; older_than_days: number; export_url?: string }>('/signals/history/clean', {
    params: { older_than_days: olderThanDays },
  });
  return data;
}

export async function listSignalHistory(
  personId?: string,
  spotId?: string,
  page = 1,
  pageSize = 20,
): Promise<PaginatedSignalHistory> {
  const params: Record<string, string | number> = { page, page_size: pageSize };
  if (personId) params.person_id = personId;
  if (spotId) params.spot_id = spotId;
  const { data } = await api.get<{ data: SignalHistoryItem[]; total: number; page: number; pageSize: number }>('/signals/history', { params });
  return { signals: data.data, total: data.total, page: data.page, page_size: data.pageSize };
}

// --- Ratings ---

export async function createRating(personId: string, spotId: string, score: number, comment: string): Promise<IDResponse> {
  const { data } = await api.post<IDResponse>('/ratings', {
    person_id: personId,
    spot_id: spotId,
    score,
    comment,
  });
  return data;
}

export async function listRatings(
  personId?: string,
  spotId?: string,
  page = 1,
  pageSize = 20,
): Promise<PaginatedRatings> {
  const params: Record<string, string | number> = { page, page_size: pageSize };
  if (personId) params.person_id = personId;
  if (spotId) params.spot_id = spotId;
  const { data } = await api.get<{ data: RatingListItem[]; total: number; page: number; pageSize: number }>('/ratings', { params });
  return { ratings: data.data, total: data.total, page: data.page, page_size: data.pageSize };
}

export async function deleteRating(ratingId: string): Promise<void> {
  await api.delete(`/ratings/${ratingId}`);
}

export async function getSpotRatingSummary(spotId: string): Promise<SpotRatingSummary> {
  const { data } = await api.get<SpotRatingSummary>(`/spots/${spotId}/ratings/summary`);
  return data;
}

// --- Feedback ---

export async function listFeedback(page = 1, pageSize = 20): Promise<PaginatedFeedback> {
  const { data } = await api.get<{ data: FeedbackListItem[]; total: number; page: number; pageSize: number }>('/feedback', {
    params: { page, page_size: pageSize },
  });
  return { feedbacks: data.data, total: data.total, page: data.page, page_size: data.pageSize };
}

export async function deleteFeedback(id: string): Promise<void> {
  await api.delete(`/feedback/${id}`);
}
