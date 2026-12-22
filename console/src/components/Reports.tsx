import { useCallback, useEffect, useState } from 'react';
import { Alert, Box, Button, Chip, Paper, Stack, Tab, TablePagination, Tabs, Typography } from '@mui/material';
import { listReports, resolveReport, type Report, type ReportAction } from '../api/reports';
import DangerConfirm from './DangerConfirm';

const REASONS: Record<string, string> = {
  danger: 'Danger or illegal',
  minor: 'Someone under 18',
  private: 'Private address or details',
  scam: 'Scam or fake',
  inappropriate: 'Inappropriate',
  spam: 'Spam',
  copyright: 'Copied photo or text',
};

const OUTCOMES: Record<ReportAction, string> = {
  dismiss: 'Kept',
  remove_spot: 'Spot removed',
  lock_person: 'Person locked',
  approve_photo: 'Photo approved',
  reject_photo: 'Photo rejected',
};

function heading(r: Report): string {
  if (r.kind === 'photo') return 'New photo';
  if (r.kind === 'check') return `Word check: ${r.reason}`;
  return REASONS[r.reason] ?? r.reason;
}

/** What has to be looked at: people's reports, texts the word check found, photos to approve. */
export default function Reports({ onCount }: { onCount: (open: number) => void }) {
  const [state, setState] = useState<'open' | 'done'>('open');
  const [page, setPage] = useState(0);
  const [reports, setReports] = useState<Report[] | null>(null);
  const [total, setTotal] = useState(0);
  const [busy, setBusy] = useState('');
  const [error, setError] = useState('');
  const [confirm, setConfirm] = useState<{ report: Report; action: 'remove_spot' | 'lock_person' } | null>(null);

  const load = useCallback(async () => {
    try {
      const res = await listReports(state, page + 1);
      setReports(res.reports);
      setTotal(res.total);
      if (state === 'open') onCount(res.total);
    } catch (err) {
      setError((err as Error).message);
    }
  }, [state, page, onCount]);

  useEffect(() => { load(); }, [load]);

  const act = async (report: Report, action: ReportAction) => {
    setConfirm(null);
    setBusy(report.id);
    setError('');
    try {
      await resolveReport(report.id, action);
    } catch (err) {
      setError((err as Error).message);
    }
    await load();
    setBusy('');
  };

  return (
    <Box>
      <Typography variant="h5" fontWeight="bold">Reports</Typography>
      <Tabs value={state} onChange={(_, v) => { setState(v); setPage(0); setReports(null); }} sx={{ mb: 2 }}>
        <Tab value="open" label="To review" />
        <Tab value="done" label="Handled" />
      </Tabs>
      {error && <Alert severity="error" sx={{ mb: 2 }}>{error}</Alert>}
      {reports?.length === 0 && (
        <Typography color="text.secondary" sx={{ py: 4, textAlign: 'center' }}>
          {state === 'open' ? 'Nothing to review' : 'Nothing handled yet'}
        </Typography>
      )}
      <Stack spacing={1.5}>
        {reports?.map((r) => (
          <Paper key={r.id} variant="outlined" sx={{ p: 2, borderColor: r.urgent && !r.handled_at ? 'error.main' : undefined }}>
            <Box sx={{ display: 'flex', gap: 2 }}>
              {/* A rejected or replaced photo is deleted, so only waiting ones are shown. */}
              {r.photo_url && !r.handled_at && (
                <Box component="img" src={r.photo_url} alt="The photo to approve" sx={{ width: 120, height: 120, objectFit: 'cover', borderRadius: 1 }} />
              )}
              <Box sx={{ flex: 1, minWidth: 0 }}>
                <Stack direction="row" spacing={1} alignItems="center" flexWrap="wrap" useFlexGap>
                  <Typography fontWeight="bold">{heading(r)}</Typography>
                  {r.urgent && <Chip size="small" color="error" label="Urgent" />}
                  {r.spot_held && <Chip size="small" color="warning" label="Spot hidden" />}
                  {r.person_locked && <Chip size="small" label="Person locked" />}
                  <Typography variant="caption" color="text.secondary">{new Date(r.created_at).toLocaleString()}</Typography>
                </Stack>
                {r.spot_title && <Typography variant="body2">Spot: <b>{r.spot_title}</b></Typography>}
                <Typography variant="body2">{r.spot_title ? 'Host' : 'Person'}: {r.person_name || 'deleted account'}</Typography>
                {r.kind === 'user' && (
                  <Typography variant="body2" color="text.secondary">Reported by {r.reporter_name || 'a deleted account'}</Typography>
                )}
                {r.content && (
                  <Typography variant="body2" sx={{ mt: 1, whiteSpace: 'pre-wrap', overflowWrap: 'anywhere' }}>{r.content}</Typography>
                )}
                {r.handled_at ? (
                  <Typography variant="body2" color="text.secondary" sx={{ mt: 1 }}>
                    {r.outcome && OUTCOMES[r.outcome]} by {r.handled_by}, {new Date(r.handled_at).toLocaleString()}
                  </Typography>
                ) : (
                  <Stack direction="row" spacing={1} sx={{ mt: 1.5 }} flexWrap="wrap" useFlexGap>
                    {r.kind === 'photo' ? (
                      <>
                        <Button size="small" variant="contained" disabled={!!busy} onClick={() => act(r, 'approve_photo')}>Approve photo</Button>
                        <Button size="small" variant="outlined" disabled={!!busy} onClick={() => act(r, 'reject_photo')}>Reject photo</Button>
                      </>
                    ) : (
                      <Button size="small" variant="contained" disabled={!!busy} onClick={() => act(r, 'dismiss')}>
                        {r.spot_held ? 'Approve and show spot' : 'Nothing wrong'}
                      </Button>
                    )}
                    {r.spot_id && (
                      <Button size="small" color="error" variant="outlined" disabled={!!busy} onClick={() => setConfirm({ report: r, action: 'remove_spot' })}>Remove spot</Button>
                    )}
                    {r.person_id && !r.person_locked && (
                      <Button size="small" color="error" variant="outlined" disabled={!!busy} onClick={() => setConfirm({ report: r, action: 'lock_person' })}>Lock person</Button>
                    )}
                  </Stack>
                )}
              </Box>
            </Box>
          </Paper>
        ))}
      </Stack>
      {total > 20 && (
        <TablePagination component="div" count={total} page={page} onPageChange={(_, p) => setPage(p)} rowsPerPage={20} rowsPerPageOptions={[20]} />
      )}
      <DangerConfirm
        open={!!confirm}
        title={confirm?.action === 'remove_spot' ? 'Remove this spot?' : 'Lock this person?'}
        message={confirm?.action === 'remove_spot'
          ? `"${confirm.report.spot_title}" is deleted and the people going are told it was cancelled.`
          : `${confirm?.report.person_name} can't use OUTSY and their spots are hidden. You can unlock them in People.`}
        confirmLabel={confirm?.action === 'remove_spot' ? 'Remove' : 'Lock'}
        onConfirm={() => confirm && act(confirm.report, confirm.action)}
        onCancel={() => setConfirm(null)}
      />
    </Box>
  );
}
