import { useState, useEffect, useCallback } from 'react';
import {
  Box, Typography, Table, TableBody, TableCell, TableContainer,
  TableHead, TableRow, Paper, TablePagination, CircularProgress,
  Chip, TextField, InputAdornment, ToggleButtonGroup, ToggleButton,
  IconButton, Dialog, DialogTitle, DialogContent, DialogActions,
  Button, Avatar, Divider, List, ListItem, ListItemText, Tooltip,
  Checkbox,
} from '@mui/material';
import SearchIcon from '@mui/icons-material/Search';
import VisibilityIcon from '@mui/icons-material/Visibility';
import DeleteIcon from '@mui/icons-material/Delete';
import CloseIcon from '@mui/icons-material/Close';
import { useTranslation } from 'react-i18next';
import { listSpots, deleteSpot, bulkDeleteSpots, listUserTypes } from '../api/person';
import type { SpotListItem, UserType } from '../types';
import DangerConfirm from './DangerConfirm';

// Category names as the app shows them (mobile/locales/en.json).
const CATEGORIES = [
  { id: "creativity", label: "Art & Create", color: "#E91E63" },
  { id: "food", label: "Dining", color: "#FF9800" },
  { id: "gaming", label: "Gaming", color: "#673AB7" },
  { id: "learning", label: "Learn & Grow", color: "#2196F3" },
  { id: "music", label: "Music", color: "#9C27B0" },
  { id: "nightlife", label: "Nightlife", color: "#3F51B5" },
  { id: "outdoor", label: "Outdoors", color: "#4CAF50" },
  { id: "shopping", label: "Shopping", color: "#795548" },
  { id: "sports", label: "Sports & Fun", color: "#F44336" },
  { id: "theater", label: "Theater", color: "#607D8B" },
  { id: "wellness", label: "Wellness", color: "#00BCD4" },
  { id: "work", label: "Networking", color: "#9E9E9E" },
  { id: "trucks", label: "Food Trucks", color: "#FFEB3B" },
  { id: "cars", label: "Cars & Jeeps", color: "#455A64" },
  { id: "new", label: "New & Hot", color: "#CDDC39" },
  { id: "authentic", label: "Authentic", color: "#795548" },
  { id: "other", label: "Other", color: "#757575" },
];

/** A spot's state as the map sees it: the "active" switch alone stays on after the spot has ended. */
function StatusChip({ spot }: { spot: SpotListItem }) {
  const { t } = useTranslation();
  const now = new Date();
  const timed = spot.activity_type === 'static';
  if (!spot.active || spot.archived_at) return <Chip label={t('activities.inactive')} size="small" />;
  if (timed && spot.event_end && new Date(spot.event_end) <= now) return <Chip label={t('activities.ended')} size="small" />;
  if (timed && spot.event_start && new Date(spot.event_start) > now) return <Chip label={t('activities.upcoming')} color="info" size="small" />;
  return <Chip label={t('activities.active')} color="success" size="small" />;
}

export default function Spots() {
  const { t, i18n } = useTranslation();
  const [spots, setSpots] = useState<SpotListItem[]>([]);
  const [userTypes, setUserTypes] = useState<UserType[]>([]);
  const [total, setTotal] = useState(0);
  const [page, setPage] = useState(0);
  const [rowsPerPage, setRowsPerPage] = useState(20);
  const [loading, setLoading] = useState(false);
  const [search, setSearch] = useState('');
  const [filter, setFilter] = useState<'all' | 'active' | 'upcoming' | 'inactive'>('all');

  const [viewSpot, setViewSpot] = useState<SpotListItem | null>(null);
  const [selectedIds, setSelectedIds] = useState<Set<string>>(new Set());

  const [dangerDialog, setDangerDialog] = useState<{
    open: boolean;
    title: string;
    message: string;
    confirmLabel: string;
    onConfirm: () => void;
  }>({ open: false, title: '', message: '', confirmLabel: 'Delete', onConfirm: () => {} });

  const openDanger = (title: string, message: string, confirmLabel: string, onConfirm: () => void) => {
    setDangerDialog({ open: true, title, message, confirmLabel, onConfirm });
  };
  const closeDanger = () => setDangerDialog((d) => ({ ...d, open: false }));

  const load = useCallback(async () => {
    setLoading(true);
    try {
      const [spotsData, typesData] = await Promise.all([
        listSpots(filter, page + 1, rowsPerPage),
        listUserTypes()
      ]);
      setSpots(spotsData.spots ?? []);
      setTotal(spotsData.total);
      setUserTypes(typesData || []);
      setSelectedIds(new Set()); // Reset selection on reload/page change
    } catch {
      // silent
    } finally {
      setLoading(false);
    }
  }, [page, rowsPerPage, filter]);

  useEffect(() => { load(); }, [load]);

  const signalDelete = (id: string) => {
    openDanger(
      t('activities.deleteSpot'),
      t('activities.deleteSpotConfirm'),
      t('activities.deleteForever'),
      async () => {
        closeDanger();
        try {
          await deleteSpot(id);
          if (viewSpot?.id === id) setViewSpot(null);
          load();
        } catch (err: any) {
          alert(err.response?.data?.error || 'Failed to delete spot');
        }
      },
    );
  };

  const signalBulkDelete = () => {
    const count = selectedIds.size;
    const ids = Array.from(selectedIds);
    openDanger(
      t('activities.deleteSpots', { count }),
      t('activities.deleteSpotsConfirm', { count }),
      t('activities.deleteSpotsForever', { count }),
      async () => {
        closeDanger();
        try {
          await bulkDeleteSpots(ids);
          load();
        } catch (err: any) {
          alert(err.response?.data?.error || 'Failed to bulk delete spots');
        }
      },
    );
  };

  const toggleSelect = (id: string) => {
    const next = new Set(selectedIds);
    if (next.has(id)) next.delete(id);
    else next.add(id);
    setSelectedIds(next);
  };

  const toggleSelectAll = () => {
    if (selectedIds.size === filtered.length && filtered.length > 0) {
      setSelectedIds(new Set());
    } else {
      setSelectedIds(new Set(filtered.map(s => s.id)));
    }
  };

  const filtered = search.trim()
    ? spots.filter((s) =>
        [s.title, s.name, s.email].some((f) =>
          f?.toLowerCase().includes(search.toLowerCase())
        )
      )
    : spots;

  const days = ['mon', 'tue', 'wed', 'thu', 'fri', 'sat', 'sun'];

  return (
    <Box>
      <Box sx={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', mb: 2 }}>
        <Typography variant="h5" fontWeight="bold">{t('activities.title')}</Typography>
        <Box sx={{ display: 'flex', alignItems: 'center', gap: 2 }}>
          {selectedIds.size > 0 && (
            <Button
              variant="contained"
              color="error"
              size="small"
              startIcon={<DeleteIcon />}
              onClick={signalBulkDelete}
            >
              {t('activities.deleteSelected', { count: selectedIds.size })}
            </Button>
          )}
          <Chip label={t('activities.total', { count: total })} variant="outlined" />
        </Box>
      </Box>

      <Box sx={{ display: 'flex', gap: 2, mb: 2, flexWrap: 'wrap' }}>
        <TextField
          size="small"
          placeholder={t('activities.search')}
          value={search}
          onChange={(e) => setSearch(e.target.value)}
          sx={{ width: 300 }}
          InputProps={{
            startAdornment: (
              <InputAdornment position="start"><SearchIcon /></InputAdornment>
            ),
          }}
        />
        <ToggleButtonGroup
          size="small"
          value={filter}
          exclusive
          onChange={(_, v) => { if (v) { setFilter(v); setPage(0); } }}
        >
          <ToggleButton value="all">{t('activities.all')}</ToggleButton>
          <ToggleButton value="active">{t('activities.active')}</ToggleButton>
          <ToggleButton value="upcoming">{t('activities.upcoming')}</ToggleButton>
          <ToggleButton value="inactive">{t('activities.inactive')}</ToggleButton>
        </ToggleButtonGroup>
      </Box>

      {loading ? (
        <Box sx={{ display: 'flex', justifyContent: 'center', py: 4 }}>
          <CircularProgress />
        </Box>
      ) : filtered.length === 0 ? (
        <Typography color="text.secondary" sx={{ py: 4, textAlign: 'center' }}>
          {t('activities.noSpots')}
        </Typography>
      ) : (
        <TableContainer component={Paper} variant="outlined">
          <Table size="small">
            <TableHead>
              <TableRow>
                <TableCell padding="checkbox">
                  <Checkbox
                    size="small"
                    indeterminate={selectedIds.size > 0 && selectedIds.size < filtered.length}
                    checked={filtered.length > 0 && selectedIds.size === filtered.length}
                    onChange={toggleSelectAll}
                  />
                </TableCell>
                <TableCell>{t('common.title')}</TableCell>
                <TableCell>{t('activities.organizer')}</TableCell>
                <TableCell>{t('common.email')}</TableCell>
                <TableCell>{t('common.active')}</TableCell>
                <TableCell>{t('common.rating')}</TableCell>
                <TableCell>{t('common.created')}</TableCell>
                <TableCell align="right">{t('common.actions')}</TableCell>
              </TableRow>
            </TableHead>
            <TableBody>
              {filtered.map((s) => (
                <TableRow key={s.id} hover selected={selectedIds.has(s.id)}>
                  <TableCell padding="checkbox">
                    <Checkbox
                      size="small"
                      checked={selectedIds.has(s.id)}
                      onChange={() => toggleSelect(s.id)}
                    />
                  </TableCell>
                  <TableCell>{s.title || '—'}</TableCell>
                  <TableCell>{s.name}</TableCell>
                  <TableCell>{s.email}</TableCell>
                  <TableCell>
                    <StatusChip spot={s} />
                  </TableCell>
                  <TableCell sx={{ whiteSpace: 'nowrap' }}>
                    {s.rating_count ? `★ ${s.avg_score.toFixed(1)} (${s.rating_count})` : '—'}
                  </TableCell>
                  <TableCell>{new Date(s.created_at).toLocaleDateString()}</TableCell>
                  <TableCell align="right">
                    <Tooltip title={t('common.view', { defaultValue: 'View' })}>
                      <IconButton size="small" onClick={() => setViewSpot(s)}>
                        <VisibilityIcon fontSize="small" />
                      </IconButton>
                    </Tooltip>
                    <Tooltip title={t('common.delete', { defaultValue: 'Delete' })}>
                      <IconButton size="small" color="error" onClick={() => signalDelete(s.id)}>
                        <DeleteIcon fontSize="small" />
                      </IconButton>
                    </Tooltip>
                  </TableCell>
                </TableRow>
              ))}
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
      )}

      <DangerConfirm
        open={dangerDialog.open}
        title={dangerDialog.title}
        message={dangerDialog.message}
        confirmLabel={dangerDialog.confirmLabel}
        onConfirm={dangerDialog.onConfirm}
        onCancel={closeDanger}
      />

      <Dialog open={Boolean(viewSpot)} onClose={() => setViewSpot(null)} maxWidth="sm" fullWidth>
        {viewSpot && (() => {
          const categoryIds = viewSpot.categories ?? [];
          const description = viewSpot.message;
          return (
            <>
              <DialogTitle sx={{ fontWeight: 'bold', display: 'flex', alignItems: 'center', gap: 1 }}>
                <Box sx={{ flex: 1, minWidth: 0, overflowWrap: 'anywhere' }}>{viewSpot.title || viewSpot.name}</Box>
                <IconButton onClick={() => setViewSpot(null)} aria-label={t('common.close')} edge="end">
                  <CloseIcon />
                </IconButton>
              </DialogTitle>
              <DialogContent dividers>
                <Box sx={{ display: 'flex', flexDirection: 'column', gap: 2 }}>
                  <Box sx={{ display: 'flex', justifyContent: 'center', mb: 1 }}>
                    <Avatar
                      src={viewSpot.photo_url}
                      sx={{ width: 120, height: 120, border: '2px solid #eee' }}
                      variant="rounded"
                    >
                      {viewSpot.title?.[0] || viewSpot.name?.[0]}
                    </Avatar>
                  </Box>

                  {categoryIds.length > 0 && (
                    <Box sx={{ display: 'flex', gap: 1, flexWrap: 'wrap', mb: 1 }}>
                      {categoryIds.map(id => {
                        const cat = CATEGORIES.find(c => c.id === id);
                        if (!cat) return null;
                        return (
                          <Chip
                            key={id}
                            label={t(`categories.${cat.id}`, { defaultValue: cat.label })}
                            size="small"
                            sx={{
                              backgroundColor: cat.color,
                              color: '#fff',
                              fontWeight: 'bold',
                              fontSize: '0.7rem'
                            }}
                          />
                        );
                      })}
                    </Box>
                  )}
                  
                  <Box>
                    <Typography variant="subtitle2" color="text.secondary">
                      {t('common.message')}
                    </Typography>
                    <Typography variant="body1" sx={{ whiteSpace: 'pre-wrap' }}>
                      {description || '—'}
                    </Typography>
                  </Box>

                  <Divider />

                  <Box sx={{ display: 'flex', flexWrap: 'wrap', gap: 2 }}>
                    <Box sx={{ flex: '1 1 40%' }}>
                      <Typography variant="subtitle2" color="text.secondary">{t('activities.organizer')}</Typography>
                      <Typography variant="body2">{viewSpot.name}</Typography>
                      {(viewSpot.user_type_info || userTypes.find(ut => ut.id === viewSpot.user_type)) && (() => {
                        const ut = viewSpot.user_type_info || userTypes.find(ut => ut.id === viewSpot.user_type);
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
                    <Box sx={{ flex: '1 1 40%' }}>
                      <Typography variant="subtitle2" color="text.secondary">{t('common.email')}</Typography>
                      <Typography variant="body2">{viewSpot.email || '—'}</Typography>
                    </Box>
                    <Box sx={{ flex: '1 1 40%' }}>
                      <Typography variant="subtitle2" color="text.secondary">{t('common.phone')}</Typography>
                      <Typography variant="body2">{viewSpot.phone || '—'}</Typography>
                    </Box>
                    <Box sx={{ flex: '1 1 40%' }}>
                      <Typography variant="subtitle2" color="text.secondary">{t('common.active')}</Typography>
                      <Box sx={{ mt: 0.5 }}>
                        <StatusChip spot={viewSpot} />
                      </Box>
                    </Box>
                    <Box sx={{ flex: '1 1 40%' }}>
                      <Typography variant="subtitle2" color="text.secondary">{t('common.rating')}</Typography>
                      <Typography variant="body2">
                        {viewSpot.rating_count ? `★ ${viewSpot.avg_score.toFixed(1)} (${viewSpot.rating_count})` : '—'}
                      </Typography>
                    </Box>
                    <Box sx={{ flex: '1 1 40%' }}>
                      <Typography variant="subtitle2" color="text.secondary">{t('common.created')}</Typography>
                      <Typography variant="body2">{new Date(viewSpot.created_at).toLocaleString()}</Typography>
                    </Box>
                    {viewSpot.updated_at && (
                      <Box sx={{ flex: '1 1 40%' }}>
                        <Typography variant="subtitle2" color="text.secondary">{t('activities.updated')}</Typography>
                        <Typography variant="body2">{new Date(viewSpot.updated_at).toLocaleString()}</Typography>
                      </Box>
                    )}
                  </Box>

                  {viewSpot.lat != null && viewSpot.lng != null && (
                    <Box>
                      <Typography variant="subtitle2" color="text.secondary">{t('activities.location')}</Typography>
                      <Typography variant="body2" sx={{ fontWeight: 'bold' }}>
                        {viewSpot.location_name || 'Unnamed Location'}
                      </Typography>
                      <Typography variant="caption" color="text.secondary" sx={{ display: 'block' }}>
                        {viewSpot.lat.toFixed(6)}, {viewSpot.lng.toFixed(6)}
                        <Button
                          size="small"
                          sx={{ ml: 1, textTransform: 'none', py: 0, minWidth: 0 }}
                          onClick={() => window.open(`https://www.google.com/maps?q=${viewSpot.lat},${viewSpot.lng}`, '_blank')}
                        >
                          {t('activities.openMaps')}
                        </Button>
                      </Typography>
                    </Box>
                  )}

                  {(viewSpot.event_start || viewSpot.event_end) && (
                    <Box sx={{ bgcolor: '#fff9c4', p: 1.5, borderRadius: 1, border: '1px solid #fbc02d' }}>
                      <Typography variant="subtitle2" color="orange" sx={{ fontWeight: 'bold' }}>{t('activities.eventPeriod')}</Typography>
                      <Typography variant="body2">
                        <strong>{t('activities.from')}:</strong> {viewSpot.event_start ? new Date(viewSpot.event_start).toLocaleString() : '—'}
                      </Typography>
                      <Typography variant="body2">
                        <strong>{t('activities.to')}:</strong> {viewSpot.event_end ? new Date(viewSpot.event_end).toLocaleString() : '—'}
                      </Typography>
                    </Box>
                  )}

                  {viewSpot.working_hours && (
                    <Box>
                      <Typography variant="subtitle2" color="text.secondary" sx={{ mb: 1 }}>{t('activities.workingHours')}</Typography>
                      <List disablePadding>
                        {days.map((day) => {
                          const wh = viewSpot.working_hours?.[day];
                          return (
                            <ListItem key={day} sx={{ py: 0, px: 0 }}>
                              <ListItemText
                                primary={day.toUpperCase()}
                                primaryTypographyProps={{ variant: 'caption', fontWeight: 'bold', sx: { width: 40, display: 'inline-block' } }}
                                secondary={wh ? `${wh.start} – ${wh.end}` : t('activities.closed')}
                                secondaryTypographyProps={{ variant: 'caption', sx: { display: 'inline' } }}
                              />
                            </ListItem>
                          );
                        })}
                      </List>
                    </Box>
                  )}
                </Box>
              </DialogContent>
              <DialogActions sx={{ px: 3, py: 2, gap: 1 }}>
                <Button
                  variant="outlined"
                  color="error"
                  startIcon={<DeleteIcon />}
                  onClick={() => signalDelete(viewSpot.id)}
                >
                  {t('common.delete', { defaultValue: 'Delete' })}
                </Button>
                <Button variant="contained" disableElevation onClick={() => setViewSpot(null)}>{t('common.close')}</Button>
              </DialogActions>
            </>
          );
        })()}
      </Dialog>
    </Box>
  );
}