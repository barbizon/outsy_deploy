import { api } from './person';

/** How often people are notified (admin only). */
export interface NotificationLimits {
  /** After a circle invite, a person hears nothing more from that host for this long. */
  invite_quiet_minutes: number;
  /** The most new-spot notifications (circle invites and "near your place") a person gets in a day. */
  new_spot_daily: number;
  /** The most "near your place" notifications a person gets in a day. */
  near_place_daily: number;
  /** After "people are coming", a host hears nothing more about that spot for this long. */
  pulse_quiet_minutes: number;
  /** After "the host changed something", the people going hear nothing more about that spot for this long. */
  change_quiet_minutes: number;
  /** "Near your place" only for spots that fit the person's interests; off: every new public spot nearby. */
  near_match_interests: boolean;
}

export async function getNotificationLimits(): Promise<NotificationLimits> {
  const { data } = await api.get<NotificationLimits>('/notifications/limits');
  return data;
}

export async function saveNotificationLimits(limits: NotificationLimits): Promise<void> {
  await api.put('/notifications/limits', limits);
}
