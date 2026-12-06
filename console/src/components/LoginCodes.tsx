import { useEffect, useState } from 'react';
import {
  Alert, Box, Button, CircularProgress, FormControl, FormControlLabel, FormHelperText, Radio, RadioGroup, Stack, TextField,
} from '@mui/material';
import {
  getLoginCodeDelivery, saveLoginCodeDelivery, testLoginCodeDelivery, type CodeMethod, type LoginCodeDelivery,
} from '../api/loginCodes';
import Section from './Section';

const METHODS: { value: CodeMethod; label: string; help: string }[] = [
  { value: 'app', label: 'No email: the app gets the code', help: 'Nothing is sent and the app fills the code in. Does not prove the address.' },
  { value: 'script', label: 'Email through Google Apps Script', help: 'A script on the OUTSY Gmail account sends the email. Works on hosting that blocks mail ports. About 100 emails a day.' },
  { value: 'smtp', label: 'Email through the mail server (SMTP)', help: "Uses the server's SMTP settings. Does not work where mail ports are blocked." },
];

function reason(err: unknown): string {
  return (err instanceof Error && err.message) || 'The server did not answer.';
}

/** System → Login codes & email: how the 6-digit login code reaches a person. Applies as soon as it is saved. */
export default function LoginCodes() {
  const [delivery, setDelivery] = useState<LoginCodeDelivery | null>(null);
  const [saved, setSaved] = useState<LoginCodeDelivery | null>(null);
  const [testTo, setTestTo] = useState('');
  const [busy, setBusy] = useState<'' | 'save' | 'test'>('');
  const [result, setResult] = useState<{ ok: boolean; text: string } | null>(null);

  useEffect(() => {
    getLoginCodeDelivery()
      .then((d) => { setDelivery(d); setSaved(d); })
      .catch((err) => setResult({ ok: false, text: reason(err) }));
  }, []);

  if (!delivery) {
    return result ? <Alert severity="error">{result.text}</Alert> : null;
  }

  const change = (patch: Partial<LoginCodeDelivery>) => {
    setDelivery({ ...delivery, ...patch });
    setResult(null);
  };
  const scriptReady = delivery.script_url.startsWith('https://') && delivery.script_key !== '';
  const valid = delivery.method !== 'script' || scriptReady;
  const changed = JSON.stringify(delivery) !== JSON.stringify(saved);

  const run = async (what: 'save' | 'test') => {
    setBusy(what);
    setResult(null);
    try {
      if (what === 'save') {
        await saveLoginCodeDelivery(delivery);
        setSaved(delivery);
        setResult({ ok: true, text: 'Saved. New logins use it now.' });
      } else {
        await testLoginCodeDelivery(delivery, testTo.trim());
        setResult({ ok: true, text: `Test email sent to ${testTo.trim()}. Check the inbox (and spam).` });
      }
    } catch (err) {
      setResult({ ok: false, text: reason(err) });
    } finally {
      setBusy('');
    }
  };

  return (
    <Stack spacing={3} sx={{ maxWidth: 620 }}>
      <Section title="How the login code is sent" about="How the 6-digit login code reaches a person. A change applies at once, with no restart and no new app.">
        <FormControl>
          <RadioGroup value={delivery.method} onChange={(e) => change({ method: e.target.value as CodeMethod })}>
            {METHODS.map((m) => (
              <Box key={m.value} sx={{ mb: 1 }}>
                <FormControlLabel value={m.value} control={<Radio size="small" />} label={m.label} />
                <FormHelperText sx={{ ml: 4, mt: -0.5 }}>{m.help}</FormHelperText>
              </Box>
            ))}
          </RadioGroup>
        </FormControl>
      </Section>

      {delivery.method === 'script' && (
        <Section title="Google Apps Script" about="Where the script that sends the email lives, and the secret it expects.">
          <TextField
            size="small"
            label="Script web app address"
            placeholder="https://script.google.com/macros/s/…/exec"
            value={delivery.script_url}
            onChange={(e) => change({ script_url: e.target.value.trim() })}
          />
          <TextField
            size="small"
            label="Script key"
            helperText="The same secret that is written at the top of the script."
            value={delivery.script_key}
            onChange={(e) => change({ script_key: e.target.value.trim() })}
          />
        </Section>
      )}

      {delivery.method !== 'app' && (
        <Section title="Test email" about="Sends one email with the settings above, saved or not.">
          <Box sx={{ display: 'flex', gap: 1, alignItems: 'flex-start' }}>
            <TextField
              size="small"
              type="email"
              label="Send a test email to"
              value={testTo}
              onChange={(e) => setTestTo(e.target.value)}
              sx={{ flex: 1 }}
            />
            <Button variant="outlined" onClick={() => run('test')} disabled={!valid || !testTo.includes('@') || busy !== ''} sx={{ minWidth: 110, height: 40 }}>
              {busy === 'test' ? <CircularProgress size={18} /> : 'Send test'}
            </Button>
          </Box>
        </Section>
      )}

      {result && <Alert severity={result.ok ? 'success' : 'error'}>{result.text}</Alert>}

      <Box sx={{ display: 'flex', justifyContent: 'flex-end' }}>
        <Button variant="contained" onClick={() => run('save')} disabled={!valid || !changed || busy !== ''} sx={{ minWidth: 90 }}>
          {busy === 'save' ? <CircularProgress size={18} color="inherit" /> : 'Save'}
        </Button>
      </Box>
    </Stack>
  );
}
