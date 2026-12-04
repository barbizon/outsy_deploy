import { useState, useEffect, useCallback } from 'react';
import {
  Box, Typography, Table, TableBody, TableCell, TableContainer,
  TableHead, TableRow, Paper, CircularProgress,
  IconButton, Tooltip, Button,
  Dialog, DialogTitle, DialogContent, DialogActions, Alert,
  TextField, Divider, Checkbox, FormControlLabel, FormGroup,
} from '@mui/material';
import EditIcon from '@mui/icons-material/Edit';
import AddIcon from '@mui/icons-material/Add';
import { useTranslation } from 'react-i18next';
import { listUserTypes, createUserType, updateUserType, listBusinessServices } from '../api/person';
import { LANGUAGES } from '../i18n';
import type { UserType, BusinessService } from '../types';

export default function UserTypes() {
  const { t } = useTranslation();
  const [types, setTypes] = useState<UserType[]>([]);
  const [allServices, setAllServices] = useState<BusinessService[]>([]);
  const [loading, setLoading] = useState(false);

  // Add/Edit dialog
  const [open, setOpen] = useState(false);
  const [editId, setEditId] = useState<number | null>(null);
  const [name, setName] = useState('');
  const [description, setDescription] = useState('');
  const [id, setId] = useState<number>(0);
  const [nameTranslated, setNameTranslated] = useState<Record<string, string>>(
    Object.keys(LANGUAGES).reduce((acc, lang) => ({ ...acc, [lang]: '' }), {})
  );
  const [descriptionTranslated, setDescriptionTranslated] = useState<Record<string, string>>(
    Object.keys(LANGUAGES).reduce((acc, lang) => ({ ...acc, [lang]: '' }), {})
  );
  const [selectedServices, setSelectedServices] = useState<number[]>([]);
  const [error, setError] = useState('');
  const [submitting, setSubmitting] = useState(false);

  const load = useCallback(async () => {
    setLoading(true);
    try {
      const [data, servicesData] = await Promise.all([
        listUserTypes(),
        listBusinessServices()
      ]);
      setTypes(data || []);
      setAllServices(servicesData || []);
    } catch {
      // silent
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => { load(); }, [load]);

  const openAdd = () => {
    setEditId(null);
    setId(types.length > 0 ? Math.max(...types.map(t => t.id)) + 1 : 0);
    setName('');
    setDescription('');
    setNameTranslated(Object.keys(LANGUAGES).reduce((acc, lang) => ({ ...acc, [lang]: '' }), {}));
    setDescriptionTranslated(Object.keys(LANGUAGES).reduce((acc, lang) => ({ ...acc, [lang]: '' }), {}));
    setSelectedServices([]);
    setError('');
    setOpen(true);
  };

  const openEdit = (type: UserType) => {
    setEditId(type.id);
    setId(type.id);
    setName(type.name);
    setDescription(type.description);
    
    // Merge existing translations with empty strings for all possible languages
    const newNameTrans = Object.keys(LANGUAGES).reduce((acc, lang) => ({
      ...acc,
      [lang]: type.name_translated?.[lang] || ''
    }), {});
    const newDescTrans = Object.keys(LANGUAGES).reduce((acc, lang) => ({
      ...acc,
      [lang]: type.description_translated?.[lang] || ''
    }), {});
    
    setNameTranslated(newNameTrans);
    setDescriptionTranslated(newDescTrans);
    setSelectedServices(type.service_ids || []);
    setError('');
    setOpen(true);
  };

  const toggleService = (serviceId: number) => {
    setSelectedServices(prev =>
      prev.includes(serviceId)
        ? prev.filter(sid => sid !== serviceId)
        : [...prev, serviceId]
    );
  };

  const handleSave = async () => {
    if (!name.trim()) {
      setError('Name is required');
      return;
    }
    setSubmitting(true);
    try {
      if (editId !== null) {
        await updateUserType(editId, name.trim(), description.trim(), nameTranslated, descriptionTranslated, selectedServices);
      } else {
        await createUserType(id, name.trim(), description.trim(), nameTranslated, descriptionTranslated, selectedServices);
      }
      setOpen(false);
      load();
    } catch (err: any) {
      setError(err?.message || 'Failed to save');
    } finally {
      setSubmitting(false);
    }
  };

  return (
    <Box>
      <Box sx={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', mb: 2 }}>
        <Typography variant="h5" fontWeight="bold">{t('nav.userTypes', { defaultValue: 'User Types' })}</Typography>
        <Button
          variant="contained"
          size="small"
          startIcon={<AddIcon />}
          onClick={openAdd}
        >
          {t('common.add')}
        </Button>
      </Box>

      {loading ? (
        <Box sx={{ display: 'flex', justifyContent: 'center', py: 4 }}>
          <CircularProgress />
        </Box>
      ) : (
        <TableContainer component={Paper} variant="outlined">
          <Table size="small">
            <TableHead>
              <TableRow>
                <TableCell>{t('common.id')}</TableCell>
                <TableCell>{t('common.name')}</TableCell>
                <TableCell>{t('common.description')}</TableCell>
                <TableCell>{t('common.services')}</TableCell>
                <TableCell>{t('common.translations')}</TableCell>
                <TableCell align="center">{t('common.actions')}</TableCell>
              </TableRow>
            </TableHead>
            <TableBody>
              {types.map((type) => (
                <TableRow key={type.id} hover>
                  <TableCell>{type.id}</TableCell>
                  <TableCell>{type.name}</TableCell>
                  <TableCell>{type.description || '—'}</TableCell>
                  <TableCell>
                    {type.service_ids?.length ? (
                      <Box sx={{ display: 'flex', flexWrap: 'wrap', gap: 0.5 }}>
                        {type.service_ids.map(sid => {
                          const s = allServices.find(as => as.id === sid);
                          return s ? <Box key={sid} sx={{ bgcolor: 'action.hover', px: 1, borderRadius: 1, fontSize: '0.75rem' }}>{s.key}</Box> : null;
                        })}
                      </Box>
                    ) : '—'}
                  </TableCell>
                  <TableCell>
                    {Object.entries(LANGUAGES).map(([lang, cfg]) => (
                      <Box key={lang} component="span" sx={{ mr: 1, fontSize: '0.75rem', opacity: cfg.enabled ? 1 : 0.5 }}>
                        <strong>{lang.toUpperCase()}:</strong> {type.name_translated?.[lang] || '—'}
                      </Box>
                    ))}
                  </TableCell>
                  <TableCell align="center">
                    <Tooltip title={t('common.edit')}>
                      <IconButton size="small" onClick={() => openEdit(type)}>
                        <EditIcon />
                      </IconButton>
                    </Tooltip>
                  </TableCell>
                </TableRow>
              ))}
            </TableBody>
          </Table>
        </TableContainer>
      )}

      <Dialog open={open} onClose={() => setOpen(false)} maxWidth="sm" fullWidth>
        <DialogTitle>{editId !== null ? t('userTypes.editTitle') : t('userTypes.addTitle')}</DialogTitle>
        <DialogContent>
          {error && <Alert severity="error" sx={{ mb: 2 }}>{error}</Alert>}
          <TextField
            fullWidth
            label={t('common.id')}
            type="number"
            value={id}
            onChange={(e) => setId(Number(e.target.value))}
            margin="normal"
            disabled={editId !== null}
            required
          />
          <TextField
            fullWidth
            label={t('userTypes.internalName')}
            value={name}
            onChange={(e) => setName(e.target.value)}
            margin="normal"
            required
            autoFocus
          />
          <TextField
            fullWidth
            label={t('common.description')}
            value={description}
            onChange={(e) => setDescription(e.target.value)}
            margin="normal"
            multiline
            rows={2}
          />

          <Divider sx={{ my: 2 }} />
          <Typography variant="subtitle2" sx={{ mb: 1 }}>{t('common.services')}</Typography>
          <FormGroup sx={{ display: 'grid', gridTemplateColumns: '1fr 1fr' }}>
            {allServices.map(service => (
              <FormControlLabel
                key={service.id}
                control={
                  <Checkbox
                    size="small"
                    checked={selectedServices.includes(service.id)}
                    onChange={() => toggleService(service.id)}
                  />
                }
                label={<Typography variant="body2">{service.name} ({service.key})</Typography>}
              />
            ))}
          </FormGroup>

          <Divider sx={{ my: 2 }} />
          <Typography variant="subtitle2" sx={{ mb: 1 }}>{t('userTypes.nameTranslations')}</Typography>
          <Box sx={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 2 }}>
            {Object.entries(LANGUAGES).filter(([_, cfg]) => cfg.enabled).map(([lang, cfg]) => (
              <TextField
                key={lang}
                fullWidth
                label={t('system.languageName', { defaultValue: '{{label}} Name', label: cfg.label })}
                value={nameTranslated[lang] || ''}
                onChange={(e) => setNameTranslated({ ...nameTranslated, [lang]: e.target.value })}
                margin="dense"
                size="small"
              />
            ))}
          </Box>

          <Typography variant="subtitle2" sx={{ mt: 2, mb: 1 }}>{t('userTypes.descriptionTranslations')}</Typography>
          <Box sx={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 2 }}>
            {Object.entries(LANGUAGES).filter(([_, cfg]) => cfg.enabled).map(([lang, cfg]) => (
              <TextField
                key={lang}
                fullWidth
                label={t('system.languageDescription', { defaultValue: '{{label}} Description', label: cfg.label })}
                value={descriptionTranslated[lang] || ''}
                onChange={(e) => setDescriptionTranslated({ ...descriptionTranslated, [lang]: e.target.value })}
                margin="dense"
                size="small"
                multiline
                rows={1}
              />
            ))}
          </Box>
        </DialogContent>
        <DialogActions sx={{ px: 3, pb: 2 }}>
          <Button onClick={() => setOpen(false)}>{t('common.cancel')}</Button>
          <Button variant="contained" onClick={handleSave} disabled={submitting}>
            {submitting ? t('common.loading') : t('common.save')}
          </Button>
        </DialogActions>
      </Dialog>
    </Box>
  );
}
