import { useEffect, useState } from 'react';
import { Alert, Box, Button, FormControlLabel, FormHelperText, Stack, Switch, TextField, Typography } from '@mui/material';
import { getNotificationLimits, saveNotificationLimits, type NotificationLimits as Limits } from '../api/notificationLimits';

type NumberKey = Exclude<keyof Limits, 'near_match_interests'>;

const FIELDS: { key: NumberKey; label: string; help: string }[] = [
  {
    key: 'invite_quiet_minutes',
    label: 'Circle invites: minutes between invites from one host',
    help: 'After "Dana invites you", more spots from Dana in this time send nothing. 0: every spot notifies.',
  },
  {
    key: 'new_spot_daily',
    label: 'New spots: most notifications a day per person',
    help: 'Circle invites and "new near your place" together. 0: none are sent.',
  },
  {
    key: 'near_place_daily',
    label: 'Near your place: most notifications a day per person',
    help: 'Counts inside the daily limit above. 0: none are sent.',
  },
  {
    key: 'pulse_quiet_minutes',
    label: 'People are coming: minutes between notifications per spot',
    help: 'How often a host hears who responded to one spot. 0: every response notifies.',
  },
];

/** System → Notifications: how often people are notified. Applies as soon as it is saved. */
export default function NotificationLimits() {
  const [limits, setLimits] = useState<Limits | null>(null);
  const [status, setStatus] = useState<'idle' | 'saved' | 'error'>('idle');

  useEffect(() => {
    getNotificationLimits().then(setLimits).catch(() => setStatus('error'));
  }, []);

  if (!limits) {
    return status === 'error' ? <Alert severity="error">Could not load the limits.</Alert> : null;
  }

  const valid = FIELDS.every(({ key }) => Number.isInteger(limits[key]) && limits[key] >= 0 && limits[key] <= 1440);

  const save = async () => {
    try {
      await saveNotificationLimits(limits);
      setStatus('saved');
    } catch {
      setStatus('error');
    }
  };

  return (
    <Stack spacing={3} sx={{ maxWidth: 560 }}>
      <Typography variant="body2" color="text.secondary">
        Limits on push notifications. A change applies at once; the daily counts start again at midnight and when the server restarts.
      </Typography>
      {FIELDS.map(({ key, label, help }) => (
        <TextField
          key={key}
          type="number"
          size="small"
          label={label}
          helperText={help}
          value={Number.isNaN(limits[key]) ? '' : limits[key]}
          onChange={(e) => {
            setLimits({ ...limits, [key]: e.target.value === '' ? NaN : Number(e.target.value) });
            setStatus('idle');
          }}
          slotProps={{ htmlInput: { min: 0, max: 1440 } }}
        />
      ))}
      <Box>
        <FormControlLabel
          control={
            <Switch
              checked={limits.near_match_interests}
              onChange={(e) => {
                setLimits({ ...limits, near_match_interests: e.target.checked });
                setStatus('idle');
              }}
            />
          }
          label="Near your place: only spots that fit the person's interests"
        />
        <FormHelperText>Off: every new public spot within 3 km of a saved place notifies. On: people who chose no interests still hear about all.</FormHelperText>
      </Box>
      {status === 'saved' && <Alert severity="success">Saved.</Alert>}
      {status === 'error' && <Alert severity="error">Could not save the limits.</Alert>}
      <Box sx={{ display: 'flex', justifyContent: 'flex-end' }}>
        <Button variant="contained" onClick={save} disabled={!valid}>Save</Button>
      </Box>
    </Stack>
  );
}
