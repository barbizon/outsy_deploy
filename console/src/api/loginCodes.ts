import { api } from './person';

export type CodeMethod = 'app' | 'script' | 'smtp';

/** How login codes reach people (admin only). */
export interface LoginCodeDelivery {
  method: CodeMethod;
  /** Web app address of the Google Apps Script that sends the email. */
  script_url: string;
  /** The secret the script checks. */
  script_key: string;
}

export async function getLoginCodeDelivery(): Promise<LoginCodeDelivery> {
  const { data } = await api.get<LoginCodeDelivery>('/login-codes/delivery');
  return data;
}

export async function saveLoginCodeDelivery(delivery: LoginCodeDelivery): Promise<void> {
  await api.put('/login-codes/delivery', delivery);
}

/** Sends a sample code email with these settings, saved or not. Rejects with the server's reason. */
export async function testLoginCodeDelivery(delivery: LoginCodeDelivery, to: string): Promise<void> {
  await api.post('/login-codes/test', { ...delivery, to });
}
