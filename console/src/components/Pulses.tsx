import { useState, useEffect, useCallback } from 'react';
import {
  Box, Typography, Table, TableBody, TableCell, TableContainer,
  TableHead, TableRow, Paper, TablePagination, CircularProgress,
  Chip, TextField, Autocomplete, IconButton, Dialog, DialogTitle,
  DialogContent, DialogActions, Button, Avatar, Divider, List,
  ListItem, ListItemText,
} from '@mui/material';
import VisibilityIcon from '@mui/icons-material/Visibility';
import StarIcon from '@mui/icons-material/Star';
import { useTranslation } from 'react-i18next';
import { listSpots, getSignalsForSpot, listRatings, listUserTypes } from '../api/person';
import type { SpotListItem, SignalListItem, RatingListItem, UserType } from '../types';

function timeRemaining(expiresAt: string): string {
  const diff = new Date(expiresAt).getTime() - Date.now();
  if (diff <= 0) return 'Expired';
  const mins = Math.ceil(diff / 60000);
  if (mins >= 60) return `${Math.floor(mins / 60)}h ${mins % 60}m`;
  return `${mins}m`;
}

export default function Pulses() {
  const { t, i18n } = useTranslation();

  // Spot selection
  const [spotOptions, setSpotOptions] = useState<SpotListItem[]>([]);
  const [selectedSpot, setSelectedSpot] = useState<SpotListItem | null>(null);
  const [userTypes, setUserTypes] = useState<UserType[]>([]);
  const [searchInput, setSearchInput] = useState('');
  const [loadingOptions, setLoadingOptions] = useState(false);

  // Signals list
  const [signals, setSignals] = useState<SignalListItem[]>([]);
  const [loading, setLoading] = useState(false);
  const [page, setPage] = useState(0);
  const [rowsPerPage, setRowsPerPage] = useState(20);

  // View Signal Dialog
  const [viewSignal, setViewSignal] = useState<SignalListItem | null>(null);
  const [signalRating, setSignalRating] = useState<RatingListItem | null>(null);
  const [loadingDetails, setLoadingDetails] = useState(false);

  // Load spot options
  useEffect(() => {
    setLoadingOptions(true);
    Promise.all([
      listSpots('all', 1, 100),
      listUserTypes()
    ]).then(([spotsData, typesData]) => {
      setSpotOptions(spotsData.spots ?? []);
      setUserTypes(typesData || []);
    })
    .catch(() => {})
    .finally(() => setLoadingOptions(false));
  }, []);

  // Load signals when spot selected
  const loadSignals = useCallback(async () => {
    if (!selectedSpot) {
      setSignals([]);
      return;
    }
    setLoading(true);
    try {
      const data = await getSignalsForSpot(selectedSpot.id);
      setSignals(data ?? []);
    } catch {
      setSignals([]);
    } finally {
      setLoading(false);
    }
  }, [selectedSpot]);

  useEffect(() => { loadSignals(); }, [loadSignals]);

  // Load extra details when viewing a signal
  useEffect(() => {
    if (!viewSignal || !selectedSpot) {
      setSignalRating(null);
      return;
    }

    setLoadingDetails(true);
    listRatings(viewSignal.person_id, selectedSpot.id).then(ratings => {
      // Find rating for this spot
      const r = (ratings.ratings ?? []).find(it => it.spot_id === selectedSpot.id);
      setSignalRating(r || null);
    }).catch(err => {
      console.error('Failed to load signal details', err);
    }).finally(() => {
      setLoadingDetails(false);
    });
  }, [viewSignal, selectedSpot]);

  const filteredOptions = searchInput.trim()
    ? spotOptions.filter((s) =>
        [s.title, s.name].some((f) =>
          f?.toLowerCase().includes(searchInput.toLowerCase())
        )
      )
    : spotOptions;

  const paginatedSignals = signals.slice(page * rowsPerPage, (page + 1) * rowsPerPage);

  return (
    <Box>
      <Typography variant="h5" fontWeight="bold" sx={{ mb: 2 }}>{t('joins.title')}</Typography>

      <Autocomplete
        options={filteredOptions}
        getOptionLabel={(o) => `${o.title || o.name} (${o.email})`}
        value={selectedSpot}
        onChange={(_, v) => { setSelectedSpot(v); setPage(0); }}
        inputValue={searchInput}
        onInputChange={(_, v) => setSearchInput(v)}
        loading={loadingOptions}
        renderInput={(params) => (
          <TextField
            {...params}
            size="small"
            label={t('joins.selectActivity')}
            placeholder={t('joins.searchPlaceholder')}
          />
        )}
        sx={{ mb: 3, maxWidth: 500 }}
      />

      {!selectedSpot ? (
        <Typography color="text.secondary" sx={{ py: 4, textAlign: 'center' }}>
          {t('joins.selectPrompt')}
        </Typography>
      ) : loading ? (
        <Box sx={{ display: 'flex', justifyContent: 'center', py: 4 }}>
          <CircularProgress />
        </Box>
      ) : signals.length === 0 ? (
        <Typography color="text.secondary" sx={{ py: 4, textAlign: 'center' }}>
          {t('joins.noSignals')}
        </Typography>
      ) : (
        <>
          <Chip
            label={t('joins.count', { count: signals.length })}
            variant="outlined"
            sx={{ mb: 2 }}
          />
          <TableContainer component={Paper} variant="outlined">
            <Table size="small">
              <TableHead>
                <TableRow>
                  <TableCell>{t('joins.participant')}</TableCell>
                  <TableCell>{t('common.phone')}</TableCell>
                  <TableCell>{t('common.message')}</TableCell>
                  <TableCell>{t('joins.timeLeft')}</TableCell>
                  <TableCell>{t('common.created')}</TableCell>
                  <TableCell align="right">{t('common.actions')}</TableCell>
                </TableRow>
              </TableHead>
              <TableBody>
                {paginatedSignals.map((s) => {
                  const remaining = timeRemaining(s.expires_at);
                  const expired = remaining === 'Expired';
                  return (
                    <TableRow key={s.id} hover sx={expired ? { opacity: 0.5 } : undefined}>
                      <TableCell>{s.person_name || '—'}</TableCell>
                      <TableCell>{s.person_phone}</TableCell>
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
                      <TableCell>{new Date(s.created_at).toLocaleString()}</TableCell>
                      <TableCell align="right">
                        <IconButton size="small" onClick={() => setViewSignal(s)}>
                          <VisibilityIcon fontSize="small" />
                        </IconButton>
                      </TableCell>
                    </TableRow>
                  );
                })}
              </TableBody>
            </Table>
            {signals.length > rowsPerPage && (
              <TablePagination
                component="div"
                count={signals.length}
                page={page}
                onPageChange={(_, p) => setPage(p)}
                rowsPerPage={rowsPerPage}
                onRowsPerPageChange={(e) => { setRowsPerPage(+e.target.value); setPage(0); }}
                rowsPerPageOptions={[10, 20, 50]}
              />
            )}
          </TableContainer>
        </>
      )}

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
