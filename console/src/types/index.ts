export interface WorkingHoursDay {
  start: string;
  end: string;
}

export type WorkingHours = Record<string, WorkingHoursDay | null>;

export interface SpotNearby {
  id: string;
  name: string;
  phone: string;
  email: string;
  title: string;
  message: string;
  active: boolean;
  lat: number;
  lng: number;
  distance_km: number;
  photo_url: string;
  working_hours?: WorkingHours | null;
}

export interface PaginatedSpots {
  spots: SpotNearby[];
  total: number;
  page: number;
  page_size: number;
}

export interface SpotListItem {
  id: string;
  name: string;
  phone: string;
  email: string;
  title: string;
  message: string;
  categories: string[];
  active: boolean;
  lat?: number;
  lng?: number;
  photo_url: string;
  activity_type?: string;
  working_hours?: WorkingHours | null;
  location_name?: string;
  event_start?: string;
  event_end?: string;
  /** set when the host took the spot down */
  archived_at?: string | null;
  user_type?: number;
  user_type_info?: UserType;
  updated_at?: string;
  created_at: string;
  avg_score: number;
  rating_count: number;
}

export interface PaginatedSpotList {
  spots: SpotListItem[];
  total: number;
  page: number;
  page_size: number;
}

export interface SignalListItem {
  id: string;
  person_id: string;
  person_name: string;
  person_phone: string;
  person_photo_url: string;
  lat: number;
  lng: number;
  message: string;
  user_type?: number;
  user_type_info?: UserType;
  created_at: string;
  expires_at: string;
}

/** A pulse in the admin list, with the spot it went to. */
export interface SignalAdminItem extends SignalListItem {
  spot_id: string;
  spot_title: string;
  /** the person's rating of the spot, 0 when not rated */
  score: number;
}

export interface UserType {
  id: number;
  name: string;
  description: string;
  name_translated: Record<string, string>;
  description_translated: Record<string, string>;
  created_at: string;
  service_ids?: number[];
}

export interface BusinessService {
  id: number;
  key: string;
  name: string;
  description: string;
  name_translated: Record<string, string>;
  description_translated: Record<string, string>;
  config?: any;
  created_at: string;
}

export interface UserService {
  user_id: string;
  service_id: number;
  config: any;
  updated_at: string;
  created_at: string;
}

export interface PersonListItem {
  id: string;
  name: string;
  phone: string;
  email: string;
  photo_url: string;
  locked: boolean;
  hide_phone: boolean;
  hide_email: boolean;
  phone_protected: boolean;
  user_type: number;
  user_services?: UserService[];
  created_at: string;
}

export interface PaginatedPersonList {
  persons: PersonListItem[];
  total: number;
  page: number;
  page_size: number;
}

export interface SignalPersonItem {
  id: string;
  spot_id: string;
  spot_title: string;
  spot_name: string;
  spot_photo_url: string;
  lat: number;
  lng: number;
  message: string;
  created_at: string;
  expires_at: string;
}

export interface IDResponse {
  id: string;
}

export interface ErrorResponse {
  error: string;
}

export interface SignalHistoryItem {
  id: string;
  person_id: string;
  person_name: string;
  spot_id: string;
  spot_title: string;
  lat: number;
  lng: number;
  message: string;
  duration_minutes: number;
  created_at: string;
  expires_at: string;
  reason: string;
  moved_at: string;
}

export interface PaginatedSignalHistory {
  signals: SignalHistoryItem[];
  total: number;
  page: number;
  page_size: number;
}

export interface RatingListItem {
  id: string;
  person_id: string;
  person_name: string;
  spot_id: string;
  spot_title: string;
  spot_name: string;
  score: number;
  comment: string;
  created_at: string;
}

export interface PaginatedRatings {
  ratings: RatingListItem[];
  total: number;
  page: number;
  page_size: number;
}

export interface SpotRatingSummary {
  spot_id: string;
  avg_score: number;
  total_count: number;
}

export interface FeedbackListItem {
  id: string;
  user_id: string;
  user_name: string;
  user_email: string;
  user_phone: string;
  subject: string;
  message: string;
  created_at: string;
}

export interface PaginatedFeedback {
  feedbacks: FeedbackListItem[];
  total: number;
  page: number;
  page_size: number;
}

export interface UserServiceInstance {
  id: string;
  user_id: string;
  service_key: string;
  user_config: any;
  from_date: string;
  to_date: string;
  active: boolean;
  /** Where a campaign is shown: ISO country code and one of its cities; '' = everywhere / whole country. */
  country: string;
  city: string;
  created_at: string;
  updated_at: string;
}

export interface APIError {
  message: string;
}

export interface APIEnvelope<T> {
  status: "ok" | "error";
  outsy_code: string;
  data: T | null;
  error: APIError | null;
  total?: number;
  page?: number;
  page_size?: number;
}
