import { api } from './person';

/** A city people viewed outside all our map files (shown with OpenStreetMap); one row per city. */
export interface MapMissingArea {
  id: string;
  /** ISO country code from the phone's geocoder ("IT"); empty when unknown. */
  country: string;
  /** The country's nearest city of 100,000+; empty when the country is unknown or has none. */
  city: string;
  hits: number;
  first_seen: string;
  last_seen: string;
}

/** A map file we host (a country or region); the app uses it where it covers the view. */
export interface MapSource {
  id: string;
  name: string;
  url: string;
  /** Raise after uploading a new file to the same URL: phones drop their stored copy. */
  version: number;
  active: boolean;
  /** ISO code of a map the server built; '' for maps added by URL. */
  country: string;
  /** City of a city map ("London"); '' for a whole country or a map added by URL. */
  city: string;
  /** A city map's centre. */
  lat?: number;
  lng?: number;
  status: 'queued' | 'building' | 'ready' | 'failed';
  size_bytes: number;
  /** Why a build failed. */
  error: string;
  created_at: string;
}

export interface MapCountry {
  code: string;
  name: string;
}

/** What building a country's map would cost (dry run on the server). */
export interface MapCity {
  name: string;
  lat: number;
  lng: number;
  population: number;
}

export interface MapEstimate {
  country: string;
  city: string;
  name: string;
  /** Size of the file on our server, e.g. "2.5 GB". */
  file_size: string;
  /** How much the server downloads from Protomaps to build it. */
  download: string;
}

export type MapSourceInput = Pick<MapSource, 'name' | 'url' | 'version' | 'active'>;

/** Uncovered map areas, most viewed first (admin only). */
export async function listMissingMapAreas(): Promise<MapMissingArea[]> {
  const { data } = await api.get<MapMissingArea[]>('/map/missing');
  return data ?? [];
}

export async function deleteMissingMapArea(id: string): Promise<void> {
  await api.delete(`/map/missing/${id}`);
}

export async function listMapSources(): Promise<MapSource[]> {
  const { data } = await api.get<MapSource[]>('/map/sources');
  return data ?? [];
}

export async function createMapSource(input: MapSourceInput): Promise<MapSource> {
  const { data } = await api.post<MapSource>('/map/sources', input);
  return data;
}

export async function updateMapSource(id: string, input: MapSourceInput): Promise<void> {
  await api.put(`/map/sources/${id}`, input);
}

export async function listMapCountries(): Promise<MapCountry[]> {
  const { data } = await api.get<MapCountry[]>('/map/countries');
  return data ?? [];
}

/** Cities of 100,000+ people, biggest first. */
export async function listMapCities(country: string): Promise<MapCity[]> {
  const { data } = await api.get<MapCity[]>(`/map/countries/${country}/cities`);
  return data ?? [];
}

/** Size of a country's map, or of a square of sizeKm around one of its cities. */
export async function estimateMap(country: string, city = '', sizeKm = 0): Promise<MapEstimate> {
  const { data } = await api.post<MapEstimate>('/map/estimate', { country, city, size_km: sizeKm });
  return data;
}

/**
 * First approval: the server builds the country's map, or one map per city, one after another in the
 * background. They stay off until turned on.
 */
export async function buildMap(country: string, cities: string[] = [], sizeKm = 0): Promise<MapSource[]> {
  const { data } = await api.post<MapSource[]>('/map/builds', { country, cities, size_km: sizeKm });
  return data;
}

export async function deleteMapSource(id: string): Promise<void> {
  await api.delete(`/map/sources/${id}`);
}

// ── "New" uncovered areas: seen by people since the admin last opened the Map coverage tab ──
const SEEN_KEY = 'map_coverage_seen_at';

function seenAt(): number {
  try {
    return Number(localStorage.getItem(SEEN_KEY)) || 0;
  } catch {
    return 0;
  }
}

export function markMapCoverageSeen() {
  try {
    localStorage.setItem(SEEN_KEY, String(Date.now()));
  } catch {
    /* the count just stays */
  }
}

/** True when people looked at this area after the admin last opened the tab. */
export function isNewArea(a: MapMissingArea): boolean {
  return new Date(a.last_seen).getTime() > seenAt();
}

/** English country name for an ISO code; the code itself when the browser doesn't know it. */
export function countryName(code: string): string {
  if (!code) return '';
  try {
    return new Intl.DisplayNames(['en'], { type: 'region' }).of(code) ?? code;
  } catch {
    return code;
  }
}

/** "2.5 GB" */
export function formatBytes(n: number): string {
  if (n >= 1e9) return `${(n / 1e9).toFixed(1)} GB`;
  if (n >= 1e6) return `${Math.round(n / 1e6)} MB`;
  return `${Math.round(n / 1e3)} kB`;
}
