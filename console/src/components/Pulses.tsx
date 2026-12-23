import { useState, useEffect, useCallback } from 'react';
import {
  Box, Typography, Table, TableBody, TableCell, TableContainer,
  TableHead, TableRow, Paper, TablePagination, CircularProgress,
  Chip, TextField, IconButton, ToggleButton, ToggleButtonGroup, Dialog, DialogTitle,
  DialogContent, DialogActions, Button, Avatar, Divider, List,
  ListItem, ListItemText, Alert,
} from '@mui/material';
import DeleteIcon from '@mui/icons-material/Delete';
import VisibilityIcon from '@mui/icons-material/Visibility';
import StarIcon from '@mui/icons-material/Star';
import SearchIcon from '@mui/icons-material/Search';
import { useTranslation } from 'react-i18next';
import { deletePulse, findSpots, listPulses, listRatings, listUserTypes } from '../api/person';
import type { SpotListItem, SignalAdminItem, RatingListItem, UserType } from '../types';
import DangerConfirm from './DangerConfirm';

function timeRemaining(expiresAt: string): string {
  const diff = new Date(expiresAt).getTime() - Date.now();
  if (diff <= 0) return 'Expired';
  const mins = Math.ceil(diff / 60000);
  if (mins >= 60) return `${Math.floor(mins / 60)}h ${mins % 60}m`;
  return `${mins}m`;
}

export default function Pulses() {
  const { t, i18n } = useTranslation();

  // Spot filter: type a name, Search, pick one of the found spots
  const [query, setQuery] = useState('');
  const [found, setFound] = useState<SpotListItem[] | null>(null);
  const [searching, setSearching] = useState(false);
  const [spot, setSpot] = useState<{ id: string; title: string } | null>(null);
  // Without a chosen spot: pulses of spots that are running now, start later, or are over.
  const [state, setState] = useState<'active' | 'upcoming' | 'inactive'>('active');
  const [userTypes, setUserTypes] = useState<UserType[]>([]);

  // Pulses, newest first
  const [signals, setSignals] = useState<SignalAdminItem[]>([]);
  const [total, setTotal] = useState(0);
  const [loading, setLoading] = useState(false);
  const [page, setPage] = useState(0);
  const [rowsPerPage, setRowsPerPage] = useState(20);

  const [toDelete, setToDelete] = useState<SignalAdminItem | null>(null);
  const [deleteFailed, setDeleteFailed] = useState(false);

  // View Signal Dialog
  const [viewSignal, setViewSignal] = useState<SignalAdminItem | null>(null);
  const [signalRating, setSignalRating] = useState<RatingListItem | null>(null);
  const [loadingDetails, setLoadingDetails] = useState(false);

  useEffect(() => {
    listUserTypes().then((types) => setUserTypes(types || [])).catch(() => {});
  }, []);

  const load = useCallback(async () => {
    setLoading(true);
    try {
      const res = await listPulses(spot?.id ?? null, state, page + 1, rowsPerPage);
      setSignals(res.pulses);
      setTotal(res.total);
    } catch {
      setSignals([]);
      setTotal(0);
    } finally {
      setLoading(false);
    }
  }, [spot, state, page, rowsPerPage]);

  useEffect(() => { load(); }, [load]);

  const remove = async () => {
    if (!toDelete) return;
    setToDelete(null);
    setDeleteFailed(false);
    try {
      await deletePulse(toDelete.id);
      // The last one on a page: go back a page, which loads by itself.
      if (signals.length === 1 && page > 0) setPage(page - 1);
      else await load();
    } catch {
      setDeleteFailed(true);
    }
  };

  const search = async () => {
    if (!query.trim()) {
      setFound(null);
      return;
    }
    setSearching(true);
    try {
      setFound(await findSpots(query.trim()));
    } catch {
      setFound([]);
    } finally {
      setSearching(false);
    }
  };

  const pick = (next: { id: string; title: string } | null) => {
    setSpot(next);
    setPage(0);
  };

  // Load extra details when viewing a signal
  useEffect(() => {
    if (!viewSignal) {
      setSignalRating(null);
      return;
    }

    setLoadingDetails(true);
    listRatings(viewSignal.person_id, viewSignal.spot_id).then(ratings => {
      const r = (ratings.ratings ?? []).find(it => it.spot_id === viewSignal.spot_id);
      setSignalRating(r || null);
    }).catch(err => {
      console.error('Failed to load signal details', err);
    }).finally(() => {
      setLoadingDetails(false);
    });
  }, [viewSignal]);

  return (
    <Box>
      <Typography variant="h5" fontWeight="bold" sx={{ mb: 2 }}>{t('joins.title')}</Typography>

      <ToggleButtonGroup
        size="small"
        exclusive
        value={spot ? null : state}
        onChange={(_, v) => { if (v) { setState(v); pick(null); } }}
        sx={{ mb: 2 }}
      >
        <ToggleButton value="active">{t('activities.active')}</ToggleButton>
        <ToggleButton value="upcoming">{t('activities.upcoming')}</ToggleButton>
        <ToggleButton value="inactive">{t('joins.expired')}</ToggleButton>
      </ToggleButtonGroup>

      <Box sx={{ display: 'flex', gap: 1, mb: 1.5, maxWidth: 520 }}>
        <TextField
          size="small"
          fullWidth
          placeholder={t('joins.spotName')}
          value={query}
          onChange={(e) => setQuery(e.target.value)}
          onKeyDown={(e) => { if (e.key === 'Enter') search(); }}
        />
        <Button variant="contained" startIcon={<SearchIcon />} onClick={search} disabled={searching || !query.trim()} sx={{ flexShrink: 0 }}>
          {t('joins.searchBtn')}
        </Button>
      </Box>

      {/* The chosen spot, then the spots the search found: a click shows that spot's pulses */}
      <Box sx={{ display: 'flex', flexWrap: 'wrap', gap: 1, mb: 2, minHeight: 32, alignItems: 'center' }}>
        {spot && !found?.some((f) => f.id === spot.id) && (
          <Chip label={spot.title} color="primary" onDelete={() => pick(null)} />
        )}
        {found?.map((f) => {
          const title = f.title || f.name;
          const on = spot?.id === f.id;
          return (
            <Chip
              key={f.id}
              label={title}
              color={on ? 'primary' : 'default'}
              variant={on ? 'filled' : 'outlined'}
              onClick={() => pick({ id: f.id, title })}
              onDelete={on ? () => pick(null) : undefined}
            />
          );
        })}
        {found?.length === 0 && (
          <Typography variant="body2" color="text.secondary">{t('joins.noSpotsFound')}</Typography>
        )}
      </Box>

      {deleteFailed && <Alert severity="error" onClose={() => setDeleteFailed(false)} sx={{ mb: 2 }}>{t('joins.deleteFailed')}</Alert>}

      {loading ? (
        <Box sx={{ display: 'flex', justifyContent: 'center', py: 4 }}>
          <CircularProgress />
        </Box>
      ) : signals.length === 0 ? (
        <Typography color="text.secondary" sx={{ py: 4, textAlign: 'center' }}>
          {t('joins.none')}
        </Typography>
      ) : (
        <>
          <Typography variant="body2" color="text.secondary" sx={{ mb: 1 }}>{t('joins.total', { count: total })}</Typography>
          <TableContainer component={Paper} variant="outlined">
            <Table size="small">
              <TableHead>
                <TableRow>
                  <TableCell>{t('joins.spot')}</TableCell>
                  <TableCell>{t('joins.participant')}</TableCell>
                  <TableCell>{t('common.phone')}</TableCell>
                  <TableCell>{t('common.message')}</TableCell>
                  <TableCell>{t('joins.timeLeft')}</TableCell>
                  <TableCell>{t('common.rating')}</TableCell>
                  <TableCell>{t('common.created')}</TableCell>
                  <TableCell align="right">{t('common.actions')}</TableCell>
                </TableRow>
              </TableHead>
              <TableBody>
                {signals.map((s) => {
                  const remaining = timeRemaining(s.expires_at);
                  const expired = remaining === 'Expired';
                  return (
                    <TableRow key={s.id} hover sx={expired ? { opacity: 0.5 } : undefined}>
                      <TableCell>
                        <Chip label={s.spot_title} size="small" variant="outlined" onClick={() => pick({ id: s.spot_id, title: s.spot_title })} />
                      </TableCell>
                      <TableCell>{s.person_name || '—'}</TableCell>
                      <TableCell>{s.person_phone || '—'}</TableCell>
                      <TableCell sx={{ maxWidth: 200 }}>
                        <Typography variant="body2" noWrap>{s.message || '—'}</Typography>
                      </TableCell>
                      <TableCell>
                        <Chip
                          label={remaining}
                          color={expired ? 'default' : 'success'}
                          size="small"
                        />
                      </TableCell>
                      <TableCell sx={{ whiteSpace: 'nowrap' }}>{s.score ? `★ ${s.score}` : '—'}</TableCell>
                      <TableCell>{new Date(s.created_at).toLocaleString()}</TableCell>
                      <TableCell align="right" sx={{ whiteSpace: 'nowrap' }}>
                        <IconButton size="small" onClick={() => setViewSignal(s)}>
                          <VisibilityIcon fontSize="small" />
                        </IconButton>
                        <IconButton size="small" color="error" aria-label={t('common.delete')} onClick={() => setToDelete(s)}>
                          <DeleteIcon fontSize="small" />
                        </IconButton>
                      </TableCell>
                    </TableRow>
                  );
                })}
              </TableBody>
            </Table>
            <TablePagination
              component="div"
              count={total}
              page={page}
              onPageChange={(_, p) => setPage(p)}
              rowsPerPage={rowsPerPage}
              onRowsPerPageChange={(e) => { setRowsPerPage(+e.target.value); setPage(0); }}
              rowsPerPageOptions={[10, 20, 50]}
            />
          </TableContainer>
        </>
      )}

      <DangerConfirm
        open={Boolean(toDelete)}
        title={t('joins.deleteTitle')}
        message={t('joins.deleteText', { name: toDelete?.person_name || '—', spot: toDelete?.spot_title })}
        onConfirm={remove}
        onCancel={() => setToDelete(null)}
      />

      <Dialog open={Boolean(viewSignal)} onClose={() => setViewSignal(null)} maxWidth="sm" fullWidth>
        {viewSignal && (
          <>
            <DialogTitle sx={{ fontWeight: 'bold' }}>
              {t('joins.details', { defaultValue: 'Pulse Details' })}
            </DialogTitle>
            <DialogContent dividers>
              <Box sx={{ display: 'flex', flexDirection: 'column', gap: 3 }}>
                {/* Participant Section */}
                <Box>
                  <Typography variant="subtitle2" color="text.secondary" gutterBottom>{t('joins.participant')}</Typography>
                  <Box sx={{ display: 'flex', alignItems: 'center', gap: 2 }}>
                    <Avatar src={viewSignal.person_photo_url} sx={{ width: 56, height: 56 }}>
                      {viewSignal.person_name?.[0]}
                    </Avatar>
                    <Box>
                      <Typography variant="h6">{viewSignal.person_name}</Typography>
                      <Typography variant="body2" color="text.secondary">{viewSignal.person_phone}</Typography>
                      {(viewSignal.user_type_info || userTypes.find(ut => ut.id === viewSignal.user_type)) && (() => {
                        const ut = viewSignal.user_type_info || userTypes.find(ut => ut.id === viewSignal.user_type);
                        if (!ut) return null;
                        const name = ut.name_translated?.[i18n.language] || ut.name;
                        const desc = ut.description_translated?.[i18n.language] || ut.description;
                        return (
                          <Box sx={{ mt: 0.5 }}>
                            <Chip label={name} size="small" color="primary" variant="outlined" sx={{ height: 20, fontSize: '0.65rem', fontWeight: 'bold' }} />
                            {desc && <Typography variant="caption" display="block" color="text.secondary" sx={{ mt: 0.5, fontStyle: 'italic' }}>{desc}</Typography>}
                          </Box>
                        );
                      })()}
                    </Box>
                  </Box>
                </Box>

                <Divider />

                {/* Pulse Message */}
                <Box>
                  <Typography variant="subtitle2" color="text.secondary">{t('joins.message')}</Typography>
                  <Typography variant="body1" sx={{ mt: 0.5, p: 1.5, bgcolor: '#f5f5f5', borderRadius: 1, whiteSpace: 'pre-wrap' }}>
                    {viewSignal.message || t('joins.noMessage', { defaultValue: 'No message provided' })}
                  </Typography>
                </Box>

                {/* Timing info */}
                <Box sx={{ display: 'flex', flexWrap: 'wrap', gap: 3 }}>
                  <Box>
                    <Typography variant="subtitle2" color="text.secondary">{t('joins.sentAt')}</Typography>
                    <Typography variant="body2">{new Date(viewSignal.created_at).toLocaleString()}</Typography>
                  </Box>
                  <Box>
                    <Typography variant="subtitle2" color="text.secondary">{t('joins.expiresAt')}</Typography>
                    <Typography variant="body2">{new Date(viewSignal.expires_at).toLocaleString()}</Typography>
                  </Box>
                </Box>

                <Divider />

                {/* Extras: Rating */}
                <Box>
                  <Typography variant="subtitle2" color="text.secondary" gutterBottom>{t('joins.relationship')}</Typography>
                  {loadingDetails ? (
                    <CircularProgress size={20} />
                  ) : (
                    <List disablePadding>
                      <ListItem sx={{ px: 0 }}>
                        <Avatar sx={{ bgcolor: signalRating ? 'warning.light' : '#eee', mr: 2, width: 32, height: 32 }}>
                          <StarIcon sx={{ fontSize: 18, color: signalRating ? '#fff' : '#bdbdbd' }} />
                        </Avatar>
                        <ListItemText 
                          primary={signalRating ? t('joins.rated', { defaultValue: 'Rated {{score}}/5', score: signalRating.score }) : t('joins.noRating', { defaultValue: 'No Rating' })} 
                          secondary={signalRating ? signalRating.comment || t('joins.noComment', { defaultValue: 'No comment provided' }) : t('joins.noRatingInfo', { defaultValue: 'User has not rated this spot yet' })}
                        />
                      </ListItem>
                    </List>
                  )}
                </Box>
              </Box>
            </DialogContent>
            <DialogActions>
              <Button onClick={() => setViewSignal(null)}>{t('common.close')}</Button>
            </DialogActions>
          </>
        )}
      </Dialog>
    </Box>
  );
}
