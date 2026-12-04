import { useState, useEffect, useCallback } from 'react';
import {
  Box, Typography, Table, TableBody, TableCell, TableContainer,
  TableHead, TableRow, Paper, CircularProgress,
  IconButton, Tooltip, Button,
  Dialog, DialogTitle, DialogContent, DialogActions, Alert,
  TextField, Divider, FormControlLabel, Checkbox,
} from '@mui/material';
import EditIcon from '@mui/icons-material/Edit';
import AddIcon from '@mui/icons-material/Add';
import DeleteIcon from '@mui/icons-material/Delete';
import InfoOutlinedIcon from '@mui/icons-material/InfoOutlined';
import { useTranslation } from 'react-i18next';
import { listBusinessServices, createBusinessService, updateBusinessService, deleteBusinessService } from '../api/person';
import { LANGUAGES } from '../i18n';
import type { BusinessService } from '../types';
import DangerConfirm from './DangerConfirm';
import ServiceConfigHelp from './ServiceConfigHelp';

export default function BusinessServices() {
  const { t } = useTranslation();
  const [services, setServices] = useState<BusinessService[]>([]);
  const [loading, setLoading] = useState(false);

  // Add/Edit dialog
  const [open, setOpen] = useState(false);
  const [editId, setEditId] = useState<number | null>(null);
  const [key, setKey] = useState('');
  const [name, setName] = useState('');
  const [description, setDescription] = useState('');
  const [serviceConfig, setServiceConfig] = useState('');
  const [configLocked, setConfigLocked] = useState(true);
  const [showConfigUnlockConfirm, setShowConfigUnlockConfirm] = useState(false);
  const [showConfigHelp, setShowConfigHelp] = useState(false);
  const [nameTranslated, setNameTranslated] = useState<Record<string, string>>(
    Object.keys(LANGUAGES).reduce((acc, lang) => ({ ...acc, [lang]: '' }), {})
  );
  const [descriptionTranslated, setDescriptionTranslated] = useState<Record<string, string>>(
    Object.keys(LANGUAGES).reduce((acc, lang) => ({ ...acc, [lang]: '' }), {})
  );
  const [error, setError] = useState('');
  const [submitting, setSubmitting] = useState(false);

  // Delete confirm
  const [deleteItem, setDeleteItem] = useState<BusinessService | null>(null);

  const load = useCallback(async () => {
    setLoading(true);
    try {
      const data = await listBusinessServices();
      setServices(data || []);
    } catch {
      // silent
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => { load(); }, [load]);

  const openAdd = () => {
    setEditId(null);
    setKey('');
    setName('');
    setDescription('');
    setServiceConfig('');
    setConfigLocked(false);
    setNameTranslated(Object.keys(LANGUAGES).reduce((acc, lang) => ({ ...acc, [lang]: '' }), {}));
    setDescriptionTranslated(Object.keys(LANGUAGES).reduce((acc, lang) => ({ ...acc, [lang]: '' }), {}));
    setError('');
    setOpen(true);
  };

  const openEdit = (s: BusinessService) => {
    console.debug('[BusinessServices] openEdit input:', s);
    setEditId(s.id);
    setKey(s.key);
    setName(s.name);
    setDescription(s.description);
    setServiceConfig(s.config ? JSON.stringify(s.config, null, 2) : '');
    setConfigLocked(true);

    // Merge existing translations with empty strings for all possible languages
    const newNameTrans = Object.keys(LANGUAGES).reduce((acc, lang) => ({
      ...acc,
      [lang]: s.name_translated?.[lang] || ''
    }), {});
    const newDescTrans = Object.keys(LANGUAGES).reduce((acc, lang) => ({
      ...acc,
      [lang]: s.description_translated?.[lang] || ''
    }), {});

    setNameTranslated(newNameTrans);
    setDescriptionTranslated(newDescTrans);
    setError('');
    setOpen(true);
  };

  const handleSave = async () => {
    if (!key.trim() || !name.trim()) {
      setError('Key and Name are required');
      return;
    }

    let configObj = null;
    if (serviceConfig.trim()) {
      try {
        configObj = JSON.parse(serviceConfig);
      } catch (err) {
        setError('Invalid JSON in Service Config');
        return;
      }
    }

    setSubmitting(true);
    try {
      const payload = {
        key: key.trim(),
        name: name.trim(),
        description: description.trim(),
        name_translated: nameTranslated,
        description_translated: descriptionTranslated,
        config: configObj,
      };
      console.debug('[BusinessServices] handleSave payload:', payload);
      if (editId !== null) {
        await updateBusinessService(editId, payload);
      } else {
        await createBusinessService(payload);
      }
      setOpen(false);
      load();
    } catch (err: any) {
      setError(err?.message || 'Failed to save');
    } finally {
      setSubmitting(false);
    }
  };

  const handleDelete = async () => {
    if (!deleteItem) return;
    try {
      await deleteBusinessService(deleteItem.id);
      setDeleteItem(null);
      load();
    } catch (err: any) {
      alert(err?.message || 'Failed to delete');
    }
  };

  return (
    <Box>
      <Box sx={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', mb: 2 }}>
        <Typography variant="h5" fontWeight="bold">{t('businessServices.title', { defaultValue: 'Business Services' })}</Typography>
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
                <TableCell>{t('common.key')}</TableCell>
                <TableCell>{t('common.name')}</TableCell>
                <TableCell>{t('common.description')}</TableCell>
                <TableCell align="center">{t('common.actions')}</TableCell>
              </TableRow>
            </TableHead>
            <TableBody>
              {services.map((s) => (
                <TableRow key={s.id} hover>
                  <TableCell><code>{s.key}</code></TableCell>
                  <TableCell>{s.name}</TableCell>
                  <TableCell>{s.description || '—'}</TableCell>
                  <TableCell align="center">
                    <Box sx={{ display: 'flex', justifyContent: 'center', whiteSpace: 'nowrap' }}>
                      <Tooltip title={t('common.edit')}>
                        <IconButton size="small" onClick={() => openEdit(s)}>
                          <EditIcon fontSize="small" />
                        </IconButton>
                      </Tooltip>
                      <Tooltip title={t('common.delete')}>
                        <IconButton size="small" color="error" onClick={() => setDeleteItem(s)}>
                          <DeleteIcon fontSize="small" />
                        </IconButton>
                      </Tooltip>
                    </Box>
                  </TableCell>
                </TableRow>
              ))}
              {services.length === 0 && (
                <TableRow>
                  <TableCell colSpan={4} align="center" sx={{ py: 3 }}>
                    <Typography color="text.secondary">{t('businessServices.noServices')}</Typography>
                  </TableCell>
                </TableRow>
              )}
            </TableBody>
          </Table>
        </TableContainer>
      )}

      <Dialog open={open} onClose={() => setOpen(false)} maxWidth="sm" fullWidth>
        <DialogTitle>{editId !== null ? t('businessServices.editTitle') : t('businessServices.addTitle')}</DialogTitle>
        <DialogContent>
          {error && <Alert severity="error" sx={{ mb: 2 }}>{error}</Alert>}
          <TextField
            fullWidth
            label={t('businessServices.keyLabel')}
            value={key}
            onChange={(e) => setKey(e.target.value)}
            margin="normal"
            required
            autoFocus
            disabled={editId !== null}
            placeholder={t('businessServices.keyPlaceholder')}
          />
          <TextField
            fullWidth
            label={t('businessServices.internalName')}
            value={name}
            onChange={(e) => setName(e.target.value)}
            margin="normal"
            required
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
          
          <Box sx={{ mt: 2, p: 1.5, border: '1px dashed', borderColor: configLocked ? 'divider' : 'error.main', borderRadius: 1, bgcolor: configLocked ? 'transparent' : 'rgba(211, 47, 47, 0.05)' }}>
            <FormControlLabel
              control={
                <Checkbox
                  size="small"
                  checked={!configLocked}
                  onChange={(e) => {
                    if (e.target.checked) {
                      setShowConfigUnlockConfirm(true);
                    } else {
                      setConfigLocked(true);
                    }
                  }}
                  color="error"
                />
              }
              label={
                <Typography variant="caption" sx={{ fontWeight: 'bold', color: !configLocked ? 'error.main' : 'text.secondary' }}>
                  {t('businessServices.allowEditConfig')}
                </Typography>
              }
              sx={{ mb: 1, ml: 0 }}
            />
            <Tooltip title={t('businessServices.configHelpTitle')}>
              <IconButton size="small" color="primary" sx={{ mb: 1 }} onClick={() => setShowConfigHelp(true)}>
                <InfoOutlinedIcon fontSize="small" />
              </IconButton>
            </Tooltip>
            <TextField
              fullWidth
              label={t('businessServices.configLabel')}
              value={serviceConfig}
              onChange={(e) => setServiceConfig(e.target.value)}
              margin="dense"
              multiline
              rows={6}
              disabled={configLocked}
              placeholder='{ "service": "custom_marker", "fields": [ { "name": "marker_url", "type": "upload" }, { "name": "caption", "type": "text", "max_length": 15 } ] }'
              helperText={configLocked ? t('businessServices.configHelperLocked') : t('businessServices.configHelperUnlocked')}
              sx={{ '& .MuiInputBase-root': { fontFamily: 'monospace', fontSize: '0.8rem' } }}
            />
          </Box>

          <Divider sx={{ my: 3 }} />
          <Typography variant="subtitle2" sx={{ mb: 1 }}>{t('businessServices.nameTranslations')}</Typography>
          <Box sx={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 2, mb: 3 }}>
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

          <Typography variant="subtitle2" sx={{ mb: 1 }}>{t('businessServices.descriptionTranslations')}</Typography>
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
                rows={3}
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

      <ServiceConfigHelp open={showConfigHelp} onClose={() => setShowConfigHelp(false)} />

      <DangerConfirm
        open={!!deleteItem}
        title={t('businessServices.deleteTitle')}
        message={t('businessServices.deleteConfirm', { name: deleteItem?.name })}
        onConfirm={handleDelete}
        onCancel={() => setDeleteItem(null)}
      />

      <DangerConfirm
        open={showConfigUnlockConfirm}
        title={t('businessServices.unlockTitle')}
        message={t('businessServices.unlockMessage')}
        confirmLabel={t('businessServices.unlockConfirm')}
        onConfirm={() => {
          setConfigLocked(false);
          setShowConfigUnlockConfirm(false);
        }}
        onCancel={() => {
          setShowConfigUnlockConfirm(false);
        }}
      />
    </Box>
  );
}
