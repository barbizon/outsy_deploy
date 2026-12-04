import { useState } from 'react';
import { Alert, Button, Dialog, DialogActions, DialogContent, DialogTitle, Stack, TextField } from '@mui/material';
import { useTranslation } from 'react-i18next';
import { api } from '../api/person';

/** Sends a test notification to a person's phones; with a spot ID, a tap opens that spot in the app. */
export default function PushTestDialog({ person, onClose }: { person: { id: string; name: string }; onClose: () => void }) {
  const { t } = useTranslation();
  const [title, setTitle] = useState('OUTSY');
  const [body, setBody] = useState('Test notification');
  const [spotId, setSpotId] = useState('');
  const [result, setResult] = useState<{ ok: boolean; text: string } | null>(null);
  const [sending, setSending] = useState(false);

  const send = () => {
    setSending(true);
    setResult(null);
    api.post<{ sent: number }>(`/persons/${person.id}/push-test`, { title, body, spot_id: spotId.trim() })
      .then(({ data }) => setResult(data.sent > 0
        ? { ok: true, text: t('users.pushSent', { defaultValue: 'Sent to {{count}} phone(s).', count: data.sent }) }
        : { ok: false, text: t('users.pushNoPhone', { defaultValue: 'This person has no phone registered for notifications.' }) }))
      .catch((e: Error) => setResult({ ok: false, text: e.message }))
      .finally(() => setSending(false));
  };

  return (
    <Dialog open onClose={onClose} fullWidth maxWidth="xs">
      <DialogTitle>{t('users.pushTest', { defaultValue: 'Send test notification' })} · {person.name}</DialogTitle>
      <DialogContent>
        <Stack spacing={2} sx={{ mt: 1 }}>
          <TextField size="small" label={t('users.pushTitle', { defaultValue: 'Title' })} value={title} onChange={(e) => setTitle(e.target.value)} />
          <TextField size="small" label={t('users.pushBody', { defaultValue: 'Text' })} value={body} onChange={(e) => setBody(e.target.value)} />
          <TextField size="small" label={t('users.pushSpot', { defaultValue: 'Spot ID to open on tap (optional)' })} value={spotId} onChange={(e) => setSpotId(e.target.value)} />
          {result && <Alert severity={result.ok ? 'success' : 'warning'}>{result.text}</Alert>}
        </Stack>
      </DialogContent>
      <DialogActions>
        <Button onClick={onClose}>{t('common.close', { defaultValue: 'Close' })}</Button>
        <Button variant="contained" onClick={send} disabled={sending || !title.trim()}>{t('users.pushSend', { defaultValue: 'Send' })}</Button>
      </DialogActions>
    </Dialog>
  );
}
