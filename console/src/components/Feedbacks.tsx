import { useState, useEffect, useCallback } from 'react';
import {
  Box, Typography, Table, TableBody, TableCell, TableContainer,
  TableHead, TableRow, Paper, TablePagination, CircularProgress,
  Chip, TextField, InputAdornment, IconButton,
} from '@mui/material';
import SearchIcon from '@mui/icons-material/Search';
import DeleteIcon from '@mui/icons-material/Delete';
import { useTranslation } from 'react-i18next';
import { listFeedback, deleteFeedback } from '../api/person';
import type { FeedbackListItem } from '../types';

export default function Feedbacks() {
  const { t } = useTranslation();
  const [feedbacks, setFeedbacks] = useState<FeedbackListItem[]>([]);
  const [total, setTotal] = useState(0);
  const [page, setPage] = useState(0);
  const [rowsPerPage, setRowsPerPage] = useState(20);
  const [loading, setLoading] = useState(false);
  const [search, setSearch] = useState('');

  const load = useCallback(async () => {
    setLoading(true);
    try {
      const data = await listFeedback(page + 1, rowsPerPage);
      console.log('Feedback data loaded:', data);
      setFeedbacks(data.feedbacks ?? []);
      setTotal(data.total);
    } catch (err) {
      console.error('Failed to load feedback:', err);
    } finally {
      setLoading(false);
    }
  }, [page, rowsPerPage]);

  useEffect(() => { load(); }, [load]);

  const handleDelete = async (id: string) => {
    if (!window.confirm(t('feedbacks.deleteConfirm'))) return;
    try {
      await deleteFeedback(id);
      load();
    } catch (err) {
      console.error('Failed to delete feedback:', err);
      alert(t('feedbacks.deleteError'));
    }
  };

  const filtered = search.trim()
    ? feedbacks.filter((f) =>
        [f.user_name, f.user_email, f.subject, f.message].some((field) =>
          field?.toLowerCase().includes(search.toLowerCase())
        )
      )
    : feedbacks;

  return (
    <Box>
      <Box sx={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', mb: 2 }}>
        <Typography variant="h5" fontWeight="bold">{t('nav.feedbacks')}</Typography>
        <Box sx={{ display: 'flex', alignItems: 'center', gap: 1 }}>
          <Chip label={t('feedbacks.total', { count: total })} variant="outlined" />
          <IconButton onClick={load} size="small" disabled={loading} color="primary">
            <SearchIcon />
          </IconButton>
        </Box>
      </Box>

      <Box sx={{ mb: 2 }}>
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
      </Box>

      {loading ? (
        <Box sx={{ display: 'flex', justifyContent: 'center', py: 4 }}>
          <CircularProgress />
        </Box>
      ) : feedbacks.length === 0 ? (
        <Typography color="text.secondary" sx={{ py: 4, textAlign: 'center' }}>
          {t('feedbacks.noFeedbacks')}
        </Typography>
      ) : filtered.length === 0 ? (
        <Typography color="text.secondary" sx={{ py: 4, textAlign: 'center' }}>
          {t('feedbacks.noResults')}
        </Typography>
      ) : (
        <TableContainer component={Paper} variant="outlined">
          <Table size="small">
            <TableHead>
              <TableRow>
                <TableCell>{t('common.created')}</TableCell>
                <TableCell>{t('users.title')}</TableCell>
                <TableCell>{t('common.subject')}</TableCell>
                <TableCell>{t('common.message')}</TableCell>
                <TableCell align="right">{t('common.actions')}</TableCell>
              </TableRow>
            </TableHead>
            <TableBody>
              {filtered.map((f) => (
                <TableRow key={f.id} hover>
                  <TableCell sx={{ whiteSpace: 'nowrap' }}>
                    {new Date(f.created_at).toLocaleString()}
                  </TableCell>
                  <TableCell>
                    <Typography variant="body2" fontWeight="bold">{f.user_name}</Typography>
                    <Typography variant="caption" color="text.secondary">{f.user_email}</Typography>
                  </TableCell>
                  <TableCell>
                    <Chip label={f.subject} size="small" variant="outlined" />
                  </TableCell>
                  <TableCell sx={{ maxWidth: 400 }}>
                    <Typography variant="body2">{f.message}</Typography>
                  </TableCell>
                  <TableCell align="right">
                    <IconButton size="small" color="error" onClick={() => handleDelete(f.id)}>
                      <DeleteIcon fontSize="small" />
                    </IconButton>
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
            labelRowsPerPage={t('common.rowsPerPage')}
          />
        </TableContainer>
      )}
    </Box>
  );
}
