import { useEffect, useState } from 'react';
import { Alert, Box, Button, FormControlLabel, FormHelperText, Stack, Switch, TextField } from '@mui/material';
import { getSafetySettings, saveSafetySettings, type SafetySettings as Settings } from '../api/reports';
import Section from './Section';

/** System → Safety: the word check, when reports hide a spot, who gets the emails, and who may post. */
export default function SafetySettings() {
  const [settings, setSettings] = useState<Settings | null>(null);
  const [saved, setSaved] = useState('');
  const [busy, setBusy] = useState(false);
  const [result, setResult] = useState<{ ok: boolean; text: string } | null>(null);

  useEffect(() => {
    getSafetySettings()
      .then((s) => { setSettings(s); setSaved(JSON.stringify(s)); })
      .catch((err: Error) => setResult({ ok: false, text: err.message }));
  }, []);

  if (!settings) return result ? <Alert severity="error">{result.text}</Alert> : null;

  const change = (patch: Partial<Settings>) => {
    setSettings({ ...settings, ...patch });
    setResult(null);
  };

  const save = async () => {
    setBusy(true);
    try {
      await saveSafetySettings(settings);
      setSaved(JSON.stringify(settings));
      setResult({ ok: true, text: 'Saved. It applies from now on.' });
    } catch (err) {
      setResult({ ok: false, text: (err as Error).message });
    }
    setBusy(false);
  };

  return (
    <Stack spacing={3} sx={{ maxWidth: 720 }}>
      <Section title="Word check" about="One word or phrase per line, in any language. Whole words only; add * to match any ending (drug* finds drugs). Phone numbers, links and apartment numbers in a spot are always reviewed.">
        <TextField label="Refuse" helperText="The text is not accepted." multiline minRows={4} maxRows={14} value={settings.refuse_words} onChange={(e) => change({ refuse_words: e.target.value })} />
        <TextField label="Review" helperText="A spot stays hidden until you approve it. Messages, names and circles go through and appear in Reports." multiline minRows={4} maxRows={14} value={settings.review_words} onChange={(e) => change({ review_words: e.target.value })} />
      </Section>
      <Section title="Reports">
        <TextField size="small" type="number" label="Hide a spot after this many people report it" value={settings.hide_after} onChange={(e) => change({ hide_after: Number(e.target.value) })} slotProps={{ htmlInput: { min: 1 } }} />
        <TextField size="small" type="email" label="Email for urgent reports and hidden spots" helperText="Sent the same way as login codes. Empty: no email." value={settings.alert_email} onChange={(e) => change({ alert_email: e.target.value.trim() })} />
      </Section>
      <Section title="18+ and Terms">
        <Box>
          <FormControlLabel control={<Switch checked={settings.require_terms} onChange={(e) => change({ require_terms: e.target.checked })} />} label="Only people who confirmed 18+ and accepted the Terms can post" />
          <FormHelperText>Turn it on once people have the new app: older versions can't ask, so posting stops working in them.</FormHelperText>
        </Box>
      </Section>
      {result && <Alert severity={result.ok ? 'success' : 'error'}>{result.text}</Alert>}
      <Box sx={{ display: 'flex', justifyContent: 'flex-end' }}>
        <Button variant="contained" onClick={save} disabled={busy || settings.hide_after < 1 || JSON.stringify(settings) === saved}>Save</Button>
      </Box>
    </Stack>
  );
}
