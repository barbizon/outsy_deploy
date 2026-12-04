import { useState, useEffect, useCallback } from 'react';
import {
  Box, Typography, Table, TableBody, TableCell, TableContainer,
  TableHead, TableRow, Paper, TablePagination, CircularProgress,
  Chip, TextField, InputAdornment, IconButton, Tooltip, Button,
  Dialog, DialogTitle, DialogContent, DialogActions, Alert,
  Switch, FormControlLabel, MenuItem,
} from '@mui/material';
import SearchIcon from '@mui/icons-material/Search';
import EditIcon from '@mui/icons-material/Edit';
import LockIcon from '@mui/icons-material/Lock';
import LockOpenIcon from '@mui/icons-material/LockOpen';
import PersonAddIcon from '@mui/icons-material/PersonAdd';
import MapIcon from '@mui/icons-material/Map';
import NotificationsIcon from '@mui/icons-material/NotificationsNone';
import SettingsIcon from '@mui/icons-material/Settings';
import AddIcon from '@mui/icons-material/Add';
import DeleteIcon from '@mui/icons-material/Delete';
import ExpandMoreIcon from '@mui/icons-material/ExpandMore';
import ChevronRightIcon from '@mui/icons-material/ChevronRight';
import ViewListIcon from '@mui/icons-material/ViewList';
import ArrowUpwardIcon from '@mui/icons-material/ArrowUpward';
import ArrowDownwardIcon from '@mui/icons-material/ArrowDownward';
import { useTranslation } from 'react-i18next';
import { 
  listPersons, setPersonLocked, registerPerson, updatePerson, 
  listUserTypes, listBusinessServices, listUserServices, updateUserService, 
  uploadUserFile, listUserServiceInstances, createUserServiceInstance, 
  updateUserServiceInstance, deleteUserServiceInstance 
} from '../api/person';
import type { PersonListItem, UserType, BusinessService, UserService, UserServiceInstance } from '../types';
import { listMapCountries, listMapCities } from '../api/mapCoverage';
import type { MapCountry, MapCity } from '../api/mapCoverage';
import UserMapDialog from './UserMapDialog';
import PushTestDialog from './PushTestDialog';

export default function People() {
  const { t, i18n } = useTranslation();
  const [people, setPeople] = useState<PersonListItem[]>([]);
  const [userTypes, setUserTypes] = useState<UserType[]>([]);
  const [total, setTotal] = useState(0);
  const [page, setPage] = useState(0);
  const [rowsPerPage, setRowsPerPage] = useState(20);
  const [loading, setLoading] = useState(false);
  const [search, setSearch] = useState('');

  // Signal spot dialog

  // Map view dialog
  const [mapPerson, setMapPerson] = useState<PersonListItem | null>(null);
  const [pushPerson, setPushPerson] = useState<PersonListItem | null>(null);

  // User services dialog
  const [configServicesPerson, setConfigServicesPerson] = useState<PersonListItem | null>(null);

  // User service instances dialog
  const [configInstancesPerson, setConfigInstancesPerson] = useState<PersonListItem | null>(null);

  // Add person dialog
  const [addOpen, setAddOpen] = useState(false);
  const [addName, setAddName] = useState('');
  const [addPhone, setAddPhone] = useState('');
  const [addEmail, setAddEmail] = useState('');
  const [addHidePhone, setAddHidePhone] = useState(true);
  const [addHideEmail, setAddHideEmail] = useState(true);
  const [addPhoneProtected, setAddPhoneProtected] = useState(false);
  const [addUserType, setAddUserType] = useState(0);
  const [addError, setAddError] = useState('');
  const [addLoading, setAddLoading] = useState(false);

  // Edit person dialog
  const [editPerson, setEditPerson] = useState<PersonListItem | null>(null);
  const [editName, setEditName] = useState('');
  const [editPhone, setEditPhone] = useState('');
  const [editEmail, setEditEmail] = useState('');
  const [editHidePhone, setEditHidePhone] = useState(true);
  const [editHideEmail, setEditHideEmail] = useState(true);
  const [editUserType, setEditUserType] = useState(0);
  const [editError, setEditError] = useState('');
  const [editLoading, setEditLoading] = useState(false);

  const load = useCallback(async () => {
    setLoading(true);
    try {
      const [personsData, typesData] = await Promise.all([
        listPersons(page + 1, rowsPerPage),
        listUserTypes(),
      ]);
      setPeople(personsData.persons ?? []);
      setTotal(personsData.total);
      setUserTypes(typesData || []);
    } catch {
      // silent
    } finally {
      setLoading(false);
    }
  }, [page, rowsPerPage]);

  useEffect(() => { load(); }, [load]);

  const userTypeLabels = userTypes.reduce((acc, t) => {
    acc[t.id] = t.name_translated?.[i18n.language] || t.name;
    return acc;
  }, {} as Record<number, string>);

  const openEdit = (p: PersonListItem) => {
    setEditPerson(p);
    setEditName(p.name);
    setEditPhone(p.phone);
    setEditEmail(p.email);
    setEditHidePhone(p.hide_phone);
    setEditHideEmail(p.hide_email);
    setEditUserType(p.user_type || 0);
    setEditError('');
  };

  const signalEditPerson = async () => {
    if (!editPerson) return;
    setEditError('');
    const isProtected = editPerson.phone_protected;
    if (!editName.trim() || (!isProtected && !editPhone.trim()) || !editEmail.trim()) {
      setEditError(t('users.addAllFields'));
      return;
    }
    setEditLoading(true);
    try {
      const phone = isProtected ? '' : editPhone.trim();
      await updatePerson(editPerson.id, editName.trim(), phone, editEmail.trim(), editHidePhone, editHideEmail, isProtected, editUserType);
      setEditPerson(null);
      load();
    } catch (err: any) {
      const msg = err?.response?.data?.error || err?.message || 'Failed';
      setEditError(msg);
    } finally {
      setEditLoading(false);
    }
  };

  const toggleLock = async (person: PersonListItem) => {
    const newLocked = !person.locked;
    try {
      await setPersonLocked(person.id, newLocked);
      setPeople((prev) =>
        prev.map((p) => (p.id === person.id ? { ...p, locked: newLocked } : p)),
      );
    } catch {
      // silent
    }
  };

  const signalAddPerson = async () => {
    setAddError('');
    if (!addName.trim() || !addPhone.trim() || !addEmail.trim()) {
      setAddError(t('users.addAllFields'));
      return;
    }
    setAddLoading(true);
    try {
      await registerPerson(addName.trim(), addPhone.trim(), addEmail.trim(), addHidePhone, addHideEmail, addPhoneProtected, addUserType);
      setAddOpen(false);
      setAddName('');
      setAddPhone('');
      setAddEmail('');
      setAddHidePhone(true);
      setAddHideEmail(true);
      setAddPhoneProtected(false);
      setAddUserType(0);
      load();
    } catch (err: any) {
      const msg = err?.response?.data?.error || err?.message || 'Failed';
      setAddError(msg);
    } finally {
      setAddLoading(false);
    }
  };

  const filtered = search.trim()
    ? people.filter((p) =>
        [p.name, p.phone, p.email].some((f) =>
          f?.toLowerCase().includes(search.toLowerCase())
        )
      )
    : people;

  return (
    <Box>
      <Box sx={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', mb: 2 }}>
        <Typography variant="h5" fontWeight="bold">{t('users.title')}</Typography>
        <Chip label={t('users.total', { count: total })} variant="outlined" />
      </Box>

      <Box sx={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', mb: 2 }}>
        <TextField
          size="small"
          placeholder={t('users.search')}
          value={search}
          onChange={(e) => setSearch(e.target.value)}
          sx={{ width: 300 }}
          InputProps={{
            startAdornment: (
              <InputAdornment position="start"><SearchIcon /></InputAdornment>
            ),
          }}
        />
        <Button
          variant="contained"
          size="small"
          startIcon={<PersonAddIcon />}
          onClick={() => setAddOpen(true)}
          sx={{ height: 40 }}
        >
          {t('users.add')}
        </Button>
      </Box>

      {loading ? (
        <Box sx={{ display: 'flex', justifyContent: 'center', py: 4 }}>
          <CircularProgress />
        </Box>
      ) : filtered.length === 0 ? (
        <Typography color="text.secondary" sx={{ py: 4, textAlign: 'center' }}>
          {t('users.noPeople')}
        </Typography>
      ) : (
        <TableContainer component={Paper} variant="outlined">
          <Table size="small">
            <TableHead>
              <TableRow>
                <TableCell>{t('common.name')}</TableCell>
                <TableCell>{t('common.phone')}</TableCell>
                <TableCell>{t('common.email')}</TableCell>
                <TableCell>{t('common.type')}</TableCell>
                <TableCell>{t('common.created')}</TableCell>
                <TableCell align="center">{t('common.actions')}</TableCell>
              </TableRow>
            </TableHead>
            <TableBody>
              {filtered.map((p) => (
                <TableRow key={p.id} hover sx={p.locked ? { opacity: 0.6 } : undefined}>
                  <TableCell>{p.name || '—'}</TableCell>
                  <TableCell>
                    {p.phone_protected
                      ? <Chip label={t('users.phoneProtectedLabel', { defaultValue: 'Protected' })} size="small" color="warning" variant="outlined" />
                      : p.phone}
                  </TableCell>
                  <TableCell>{p.email}</TableCell>
                  <TableCell>
                    <Tooltip title={userTypes.find(ut => ut.id === p.user_type)?.description_translated?.[i18n.language] || userTypes.find(ut => ut.id === p.user_type)?.description || ''}>
                      <Chip
                        label={userTypeLabels[p.user_type] || 'Free'}
                        size="small"
                        color={p.user_type > 0 ? 'primary' : 'default'}
                        variant={p.user_type > 0 ? 'filled' : 'outlined'}
                      />
                    </Tooltip>
                  </TableCell>
                  <TableCell>{new Date(p.created_at).toLocaleDateString()}</TableCell>
                  <TableCell align="center">
                    <Box sx={{ display: 'flex', justifyContent: 'center', whiteSpace: 'nowrap' }}>
                      <Tooltip title={t('users.edit')}>
                        <IconButton
                          size="small"
                          color="default"
                          onClick={() => openEdit(p)}
                        >
                          <EditIcon fontSize="small" />
                        </IconButton>
                      </Tooltip>
                      {p.user_type > 0 && (
                        <>
                          <Tooltip title={t('users.serviceInstances', { defaultValue: 'Service Instances' })}>
                            <IconButton
                              size="small"
                              color="info"
                              onClick={() => setConfigInstancesPerson(p)}
                            >
                              <ViewListIcon fontSize="small" />
                            </IconButton>
                          </Tooltip>
                          <Tooltip title={t('users.configureServices', { defaultValue: 'Configure Services' })}>
                            <IconButton
                              size="small"
                              color="secondary"
                              onClick={() => setConfigServicesPerson(p)}
                            >
                              <SettingsIcon fontSize="small" />
                            </IconButton>
                          </Tooltip>
                        </>
                      )}
                      <Tooltip title={t('users.viewMap', { defaultValue: 'View Map' })}>
                        <IconButton
                          size="small"
                          color="primary"
                          onClick={() => setMapPerson(p)}
                        >
                          <MapIcon fontSize="small" />
                        </IconButton>
                      </Tooltip>
                      <Tooltip title={t('users.pushTest', { defaultValue: 'Send test notification' })}>
                        <IconButton size="small" color="primary" onClick={() => setPushPerson(p)}>
                          <NotificationsIcon fontSize="small" />
                        </IconButton>
                      </Tooltip>
                      <Tooltip title={p.locked ? t('users.unlock') : t('users.lock')}>
                        <IconButton
                          size="small"
                          color={p.locked ? 'error' : 'default'}
                          onClick={() => toggleLock(p)}
                        >
                          {p.locked ? <LockIcon fontSize="small" /> : <LockOpenIcon fontSize="small" />}
                        </IconButton>
                      </Tooltip>
                    </Box>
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

      {/* ... (Dialogs) ... */}

      <Dialog open={addOpen} onClose={() => setAddOpen(false)} maxWidth="xs" fullWidth>
        <DialogTitle>{t('users.addTitle')}</DialogTitle>
        <DialogContent>
          {addError && <Alert severity="error" sx={{ mb: 2 }}>{addError}</Alert>}
          <TextField
            fullWidth
            label={t('common.name')}
            value={addName}
            onChange={(e) => setAddName(e.target.value)}
            margin="normal"
            required
            autoFocus
          />
          <TextField
            fullWidth
            label={t('common.phone')}
            value={addPhone}
            onChange={(e) => setAddPhone(e.target.value)}
            margin="normal"
            required
          />
          <TextField
            fullWidth
            label={t('common.email')}
            value={addEmail}
            onChange={(e) => setAddEmail(e.target.value)}
            margin="normal"
            required
            type="email"
          />
          <TextField
            fullWidth
            select
            label={t('users.userType')}
            value={addUserType}
            onChange={(e) => setAddUserType(Number(e.target.value))}
            margin="normal"
          >
            {Object.entries(userTypeLabels).map(([value, label]) => (
              <MenuItem key={value} value={Number(value)}>
                {label}
              </MenuItem>
            ))}
          </TextField>
          <Box sx={{ mt: 2 }}>
            <Typography variant="subtitle2" color="text.secondary" sx={{ mb: 1 }}>{t('users.privacy')}</Typography>
            <FormControlLabel
              control={<Switch checked={addHidePhone} onChange={(e) => setAddHidePhone(e.target.checked)} />}
              label={t('users.hidePhone')}
            />
            <FormControlLabel
              control={<Switch checked={addHideEmail} onChange={(e) => setAddHideEmail(e.target.checked)} />}
              label={t('users.hideEmail')}
            />
            <FormControlLabel
              control={<Switch checked={addPhoneProtected} onChange={(e) => setAddPhoneProtected(e.target.checked)} />}
              label={t('users.phoneProtected')}
            />
          </Box>
        </DialogContent>
        <DialogActions sx={{ px: 3, pb: 2 }}>
          <Button onClick={() => setAddOpen(false)}>{t('common.cancel')}</Button>
          <Button variant="contained" onClick={signalAddPerson} disabled={addLoading}>
            {addLoading ? t('common.loading') : t('common.save')}
          </Button>
        </DialogActions>
      </Dialog>

      <Dialog open={!!editPerson} onClose={() => setEditPerson(null)} maxWidth="xs" fullWidth>
        <DialogTitle>{t('users.editTitle')}</DialogTitle>
        <DialogContent>
          {editError && <Alert severity="error" sx={{ mb: 2 }}>{editError}</Alert>}
          <TextField
            fullWidth
            label={t('common.name')}
            value={editName}
            onChange={(e) => setEditName(e.target.value)}
            margin="normal"
            required
            autoFocus
          />
          <TextField
            fullWidth
            label={editPerson?.phone_protected ? t('users.phoneProtectedLabel') : t('common.phone')}
            value={editPerson?.phone_protected ? t('users.phoneProtectedLabel') : editPhone}
            onChange={(e) => setEditPhone(e.target.value)}
            margin="normal"
            required
            disabled={editPerson?.phone_protected}
          />
          <TextField
            fullWidth
            label={t('common.email')}
            value={editEmail}
            onChange={(e) => setEditEmail(e.target.value)}
            margin="normal"
            required
            type="email"
          />
          <TextField
            fullWidth
            select
            label={t('users.userType')}
            value={editUserType}
            onChange={(e) => setEditUserType(Number(e.target.value))}
            margin="normal"
          >
            {Object.entries(userTypeLabels).map(([value, label]) => (
              <MenuItem key={value} value={Number(value)}>
                {label}
              </MenuItem>
            ))}
          </TextField>
          <Box sx={{ mt: 2 }}>
            <Typography variant="subtitle2" color="text.secondary" sx={{ mb: 1 }}>{t('users.privacy')}</Typography>
            {editPerson?.phone_protected && (
              <Alert severity="info" sx={{ mb: 1 }}>{t('users.phoneProtectedInfo')}</Alert>
            )}
            <FormControlLabel
              control={<Switch checked={editHidePhone} onChange={(e) => setEditHidePhone(e.target.checked)} disabled={editPerson?.phone_protected} />}
              label={t('users.hidePhone')}
            />
            <FormControlLabel
              control={<Switch checked={editHideEmail} onChange={(e) => setEditHideEmail(e.target.checked)} />}
              label={t('users.hideEmail')}
            />
          </Box>
        </DialogContent>
        <DialogActions sx={{ px: 3, pb: 2 }}>
          <Button onClick={() => setEditPerson(null)}>{t('common.cancel')}</Button>
          <Button variant="contained" onClick={signalEditPerson} disabled={editLoading}>
            {editLoading ? t('common.loading') : t('common.save')}
          </Button>
        </DialogActions>
      </Dialog>

      {pushPerson && <PushTestDialog person={pushPerson} onClose={() => setPushPerson(null)} />}
      <UserMapDialog
        open={!!mapPerson}
        user={mapPerson}
        onClose={() => setMapPerson(null)}
      />

      <UserServicesDialog
        open={!!configServicesPerson}
        user={configServicesPerson}
        userTypes={userTypes}
        onClose={() => setConfigServicesPerson(null)}
      />

      <UserServiceInstancesDialog
        open={!!configInstancesPerson}
        user={configInstancesPerson}
        userTypes={userTypes}
        onClose={() => setConfigInstancesPerson(null)}
      />
    </Box>
  );
}

function UserServicesDialog({ open, user, userTypes, onClose }: { open: boolean, user: PersonListItem | null, userTypes: UserType[], onClose: () => void }) {
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState('');
  const [services, setServices] = useState<BusinessService[]>([]);
  const [configs, setConfigs] = useState<Record<number, any>>({});
  const [uploading, setUploading] = useState<Record<number, Record<string, boolean>>>({});
  const [expandedServiceId, setExpandedServiceId] = useState<number | null>(null);

  const load = useCallback(async () => {
    if (!user) return;
    setLoading(true);
    setError('');
    try {
      const [allServices, currentServices] = await Promise.all([
        listBusinessServices(),
        listUserServices(user.id)
      ]);
      console.debug('[UserServicesDialog] load result:', { allServices, currentServices });
      setServices(allServices || []);
      
      const initialConfigs: Record<number, any> = {};
      (currentServices || []).forEach(us => {
        initialConfigs[us.service_id] = us.config || {};
      });
      setConfigs(initialConfigs);
    } catch (err: any) {
      setError(err?.message || 'Failed to load services');
    } finally {
      setLoading(false);
    }
  }, [user]);

  useEffect(() => {
    if (open && user) {
      load();
      setExpandedServiceId(null);
    }
  }, [open, user, load]);

  const userType = userTypes.find(ut => ut.id === user?.user_type);
  const availableServices = services.filter(s => userType?.service_ids?.includes(s.id));

  const toggleServiceExpand = (serviceId: number) => {
    setExpandedServiceId(prev => prev === serviceId ? null : serviceId);
  };

  const handleFieldChange = (serviceId: number, field: string, value: any) => {
    setConfigs(prev => ({
      ...prev,
      [serviceId]: {
        ...(prev[serviceId] || {}),
        [field]: value
      }
    }));
  };

  const handleSystemFieldChange = (serviceId: number, fieldName: string, value: any) => {
    setConfigs(prev => {
      const serviceConfig = prev[serviceId] || {};
      const system = { ...(serviceConfig.system || {}), [fieldName]: value };
      return {
        ...prev,
        [serviceId]: { ...serviceConfig, system }
      };
    });
  };

  const handleLoopFieldChange = (serviceId: number, loopFieldName: string, index: number, fieldName: string, value: any) => {
    setConfigs(prev => {
      const serviceConfig = prev[serviceId] || {};
      const loopData = [...(serviceConfig[loopFieldName] || [])];
      loopData[index] = { ...loopData[index], [fieldName]: value };
      return {
        ...prev,
        [serviceId]: { ...serviceConfig, [loopFieldName]: loopData }
      };
    });
  };

  const addLoopItem = (serviceId: number, loopFieldName: string) => {
    setConfigs(prev => {
      const serviceConfig = prev[serviceId] || {};
      const loopData = [...(serviceConfig[loopFieldName] || []), {}];
      return {
        ...prev,
        [serviceId]: { ...serviceConfig, [loopFieldName]: loopData }
      };
    });
  };

  const removeLoopItem = (serviceId: number, loopFieldName: string, index: number) => {
    setConfigs(prev => {
      const serviceConfig = prev[serviceId] || {};
      const loopData = (serviceConfig[loopFieldName] || []).filter((_: any, i: number) => i !== index);
      return {
        ...prev,
        [serviceId]: { ...serviceConfig, [loopFieldName]: loopData }
      };
    });
  };

  const handleFileUpload = async (serviceId: number, field: string, file: File, options: { loopFieldName?: string, index?: number, isSystem?: boolean } = {}) => {
    if (!user) return;
    const { loopFieldName, index, isSystem } = options;
    let uploadKey = field;
    if (loopFieldName !== undefined && index !== undefined) {
      uploadKey = `${loopFieldName}-${index}-${field}`;
    } else if (isSystem) {
      uploadKey = `system-${field}`;
    }

    setUploading(prev => ({ ...prev, [serviceId]: { ...(prev[serviceId] || {}), [uploadKey]: true } }));
    try {
      // Basic client-side optimization: resize image if it's too large
      const optimizedFile = await new Promise<File>((resolve) => {
        const reader = new FileReader();
        reader.onload = (e) => {
          const img = new Image();
          img.onload = () => {
            const canvas = document.createElement('canvas');
            const MAX_WIDTH = 800;
            const MAX_HEIGHT = 800;
            let width = img.width;
            let height = img.height;

            if (width > height) {
              if (width > MAX_WIDTH) {
                height *= MAX_WIDTH / width;
                width = MAX_WIDTH;
              }
            } else {
              if (height > MAX_HEIGHT) {
                width *= MAX_HEIGHT / height;
                height = MAX_HEIGHT;
              }
            }

            canvas.width = width;
            canvas.height = height;
            const ctx = canvas.getContext('2d');
            ctx?.drawImage(img, 0, 0, width, height);
            
            canvas.toBlob((blob) => {
              if (blob) {
                resolve(new File([blob], file.name, { type: 'image/jpeg', lastModified: Date.now() }));
              } else {
                resolve(file);
              }
            }, 'image/jpeg', 0.8);
          };
          img.src = e.target?.result as string;
        };
        reader.readAsDataURL(file);
      });

      const { url } = await uploadUserFile(user.id, optimizedFile);
      if (loopFieldName !== undefined && index !== undefined) {
        handleLoopFieldChange(serviceId, loopFieldName, index, field, url);
      } else if (isSystem) {
        handleSystemFieldChange(serviceId, field, url);
      } else {
        handleFieldChange(serviceId, field, url);
      }
    } catch (err: any) {
      alert(err?.message || 'Upload failed');
    } finally {
      setUploading(prev => ({ ...prev, [serviceId]: { ...(prev[serviceId] || {}), [uploadKey]: false } }));
    }
  };

  const handleSaveService = async (serviceId: number) => {
    if (!user) return;
    const configToSave = configs[serviceId] || {};
    console.debug('[UserServicesDialog] handleSaveService:', { serviceId, configToSave });
    setLoading(true);
    try {
      await updateUserService(user.id, serviceId, configToSave);
      alert('Service configuration saved');
    } catch (err: any) {
      setError(err?.message || 'Failed to load services');
    } finally {
      setLoading(false);
    }
  };

  const renderField = (serviceId: number, field: any, value: any, options: { loopFieldName?: string, index?: number, isSystem?: boolean } = {}) => {
    const isUploading = uploading[serviceId] || {};
    const { loopFieldName, index, isSystem } = options;
    let uploadKey = field.name;
    if (loopFieldName !== undefined && index !== undefined) {
      uploadKey = `${loopFieldName}-${index}-${field.name}`;
    } else if (isSystem) {
      uploadKey = `system-${field.name}`;
    }

    const helperText = [
      field.description,
      field.max_length ? `${(value || '').length}/${field.max_length}` : undefined
    ].filter(Boolean).join(' | ');

    if (field.type === 'upload') {
      return (
        <Box sx={{ display: 'flex', flexDirection: 'column', gap: 1 }}>
          <Box sx={{ display: 'flex', alignItems: 'center', gap: 2 }}>
            {value && (
              <Box component="img" src={value} sx={{ width: 40, height: 40, borderRadius: 1, objectFit: 'cover' }} />
            )}
            <Button
              variant="outlined"
              size="small"
              component="label"
              disabled={isUploading[uploadKey]}
            >
              {isUploading[uploadKey] ? 'Uploading...' : value ? 'Change File' : 'Upload File'}
              <input
                type="file"
                hidden
                accept="image/*"
                onChange={(e) => {
                  const file = e.target.files?.[0];
                  if (file) handleFileUpload(serviceId, field.name, file, options);
                }}
              />
            </Button>
            {value && <Typography variant="caption" noWrap sx={{ maxWidth: 200 }}>{value}</Typography>}
          </Box>
          {field.description && <Typography variant="caption" color="text.secondary">{field.description}</Typography>}
        </Box>
      );
    }

    if (field.type === 'text') {
      return (
        <TextField
          fullWidth
          size="small"
          value={value || ''}
          onChange={(e) => {
            const val = field.max_length ? e.target.value.slice(0, field.max_length) : e.target.value;
            if (loopFieldName !== undefined && index !== undefined) {
              handleLoopFieldChange(serviceId, loopFieldName, index, field.name, val);
            } else if (isSystem) {
              handleSystemFieldChange(serviceId, field.name, val);
            } else {
              handleFieldChange(serviceId, field.name, val);
            }
          }}
          helperText={helperText || undefined}
        />
      );
    }

    if (field.type === 'number') {
      return (
        <TextField
          fullWidth
          size="small"
          type="number"
          value={value ?? ''}
          onChange={(e) => {
            const val = e.target.value === '' ? undefined : Number(e.target.value);
            if (loopFieldName !== undefined && index !== undefined) {
              handleLoopFieldChange(serviceId, loopFieldName, index, field.name, val);
            } else if (isSystem) {
              handleSystemFieldChange(serviceId, field.name, val);
            } else {
              handleFieldChange(serviceId, field.name, val);
            }
          }}
          helperText={field.description || undefined}
        />
      );
    }

    if (field.type === 'loop') {
      const loopData = value || [];
      return (
        <Box sx={{ display: 'flex', flexDirection: 'column', gap: 1 }}>
          <Box sx={{ display: 'flex', flexDirection: 'column', gap: 2, p: 1, border: '1px dashed #ccc', borderRadius: 1 }}>
            {loopData.map((item: any, idx: number) => (
              <Box key={idx} sx={{ p: 1.5, border: '1px solid #eee', borderRadius: 1, position: 'relative', bgcolor: 'rgba(0,0,0,0.01)' }}>
                <IconButton size="small" sx={{ position: 'absolute', top: 4, right: 4 }} onClick={() => removeLoopItem(serviceId, field.name, idx)}>
                  <DeleteIcon fontSize="small" />
                </IconButton>
                <Box sx={{ display: 'flex', flexDirection: 'column', gap: 2 }}>
                  {(field.fields || []).map((sub: any) => (
                    <Box key={sub.name}>
                      <Typography variant="caption" color="text.secondary" sx={{ display: 'block', mb: 0.5 }}>{sub.name.replace(/_/g, ' ')}</Typography>
                      {renderField(serviceId, sub, item[sub.name], { loopFieldName: field.name, index: idx })}
                    </Box>
                  ))}
                  {renderSystemSection(serviceId, field.system, item.system, { loopFieldName: field.name, index: idx })}
                </Box>
              </Box>
            ))}
            <Button startIcon={<AddIcon />} size="small" onClick={() => addLoopItem(serviceId, field.name)}>Add Item</Button>
          </Box>
          {field.description && <Typography variant="caption" color="text.secondary" sx={{ ml: 1 }}>{field.description}</Typography>}
        </Box>
      );
    }

    return <Typography variant="caption" color="error">Unsupported field type: {String(field.type)}</Typography>;
  };

  const renderSystemSection = (serviceId: number, systemFields: any[], systemValues: any, options: { loopFieldName?: string, index?: number } = {}) => {
    if (!systemFields?.length) return null;
    return (
      <Box sx={{ mt: 1, p: 1.5, border: '1px dashed #ccc', borderRadius: 1, bgcolor: 'rgba(0,0,0,0.02)' }}>
        <Typography variant="caption" fontWeight="bold" color="text.secondary" sx={{ display: 'block', mb: 1, textTransform: 'uppercase' }}>
          System Configuration
        </Typography>
        <Box sx={{ display: 'flex', flexDirection: 'column', gap: 2 }}>
          {systemFields.map(f => (
            <Box key={f.name}>
              <Typography variant="caption" color="text.secondary" sx={{ display: 'block', mb: 0.5 }}>
                {f.name.replace(/_/g, ' ').toUpperCase()}
              </Typography>
              {renderField(serviceId, f, systemValues?.[f.name], { ...options, isSystem: true })}
            </Box>
          ))}
        </Box>
      </Box>
    );
  };

  return (
    <Dialog open={open} onClose={onClose} maxWidth="sm" fullWidth>
      <DialogTitle>Configure Services — {user?.name}</DialogTitle>
      <DialogContent dividers>
        {loading && !availableServices.length ? (
          <Box sx={{ display: 'flex', justifyContent: 'center', py: 4 }}><CircularProgress /></Box>
        ) : error ? (
          <Alert severity="error">{error}</Alert>
        ) : !availableServices.length ? (
          <Typography color="text.secondary">No services available for this user type ({userType?.name || 'Unknown'}).</Typography>
        ) : (
          <Box sx={{ display: 'flex', flexDirection: 'column', gap: 4 }}>
            {availableServices.map(service => {
              const config = configs[service.id] || {};
              const fields = (service.config?.fields || []) as Array<any>;
              const systemFields = (service.config?.system || []) as Array<any>;

              return (
                <Box key={service.id} sx={{ border: '1px solid #e0e0e0', borderRadius: 2, overflow: 'hidden', mb: 1 }}>
                  <Box 
                    sx={{ 
                      bgcolor: expandedServiceId === service.id ? 'rgba(25, 118, 210, 0.08)' : 'rgba(0, 0, 0, 0.02)', 
                      p: 2, 
                      cursor: 'pointer',
                      display: 'flex',
                      alignItems: 'center',
                      justifyContent: 'space-between',
                      transition: 'background-color 0.2s',
                      '&:hover': {
                        bgcolor: expandedServiceId === service.id ? 'rgba(25, 118, 210, 0.12)' : 'rgba(0, 0, 0, 0.05)',
                      }
                    }}
                    onClick={() => toggleServiceExpand(service.id)}
                  >
                    <Box sx={{ display: 'flex', alignItems: 'center', gap: 1.5 }}>
                      {expandedServiceId === service.id ? <ExpandMoreIcon color="primary" /> : <ChevronRightIcon color="action" />}
                      <Typography variant="h6" color={expandedServiceId === service.id ? 'primary' : 'text.primary'} fontWeight="bold">
                        {service.name}
                      </Typography>
                    </Box>
                    <Typography variant="caption" color="text.secondary" sx={{ fontStyle: 'italic' }}>
                      {service.key}
                    </Typography>
                  </Box>
                  
                  {expandedServiceId === service.id && (
                    <Box sx={{ p: 2, display: 'flex', flexDirection: 'column', gap: 3, borderTop: '1px solid #e0e0e0' }}>
                      {service.description && (
                        <Typography variant="body2" color="text.secondary" sx={{ mb: 1 }}>{service.description}</Typography>
                      )}
                      
                      {systemFields.length > 0 ? (
                        <Box sx={{ p: 2, bgcolor: 'rgba(0,0,0,0.02)', borderRadius: 2, border: '1px solid #eee' }}>
                          <Typography variant="caption" fontWeight="bold" color="primary" sx={{ display: 'block', mb: 1, letterSpacing: 1 }}>
                            SYSTEM CONFIGURATION
                          </Typography>
                          {renderSystemSection(service.id, systemFields, config.system)}
                        </Box>
                      ) : Array.isArray(fields) && fields.some(f => f.system?.length) ? (
                        fields.map((field) => {
                          if (!field.system || field.system.length === 0) return null;
                          
                          return (
                            <Box key={field.name} sx={{ p: 2, bgcolor: 'rgba(0,0,0,0.02)', borderRadius: 2, border: '1px solid #eee' }}>
                              <Typography variant="caption" fontWeight="bold" color="primary" sx={{ display: 'block', mb: 1, letterSpacing: 1 }}>
                                {field.name.replace(/_/g, ' ').toUpperCase()} (SYSTEM)
                              </Typography>
                              
                              {renderSystemSection(service.id, field.system, config.system)}
                            </Box>
                          );
                        })
                      ) : (
                        <Typography variant="body2" color="text.secondary" sx={{ textAlign: 'center', py: 2, fontStyle: 'italic' }}>
                          No system configuration available for this service.
                        </Typography>
                      )}
                      
                      {(systemFields.length > 0 || (Array.isArray(fields) && fields.some(f => f.system?.length))) && (
                        <Button
                          variant="contained"
                          size="small"
                          onClick={() => handleSaveService(service.id)}
                          disabled={loading}
                          sx={{ alignSelf: 'flex-end', mt: 1 }}
                        >
                          Save System Config
                        </Button>
                      )}
                    </Box>
                  )}
                </Box>
              );
            })}
          </Box>
        )}
      </DialogContent>
      <DialogActions>
        <Button onClick={onClose}>Close</Button>
      </DialogActions>
    </Dialog>
  );
}


function UserServiceInstancesDialog({ open, user, userTypes, onClose }: { open: boolean, user: PersonListItem | null, userTypes: UserType[], onClose: () => void }) {
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState('');
  const [services, setServices] = useState<BusinessService[]>([]);
  const [userServices, setUserServices] = useState<UserService[]>([]);
  const [instances, setInstances] = useState<UserServiceInstance[]>([]);

  // Instance Editor State
  const [editInstance, setEditInstance] = useState<Partial<UserServiceInstance> | null>(null);
  const [isAdding, setIsAdding] = useState(false);
  const [uploading, setUploading] = useState<Record<string, boolean>>({});

  const load = useCallback(async () => {
    if (!user) return;
    setLoading(true);
    setError('');
    try {
      const [allServices, currentServices, userInstances] = await Promise.all([
        listBusinessServices(),
        listUserServices(user.id),
        listUserServiceInstances(user.id)
      ]);
      setServices(allServices || []);
      setUserServices(currentServices || []);
      setInstances(userInstances || []);
    } catch (err: any) {
      setError(err?.message || 'Failed to load data');
    } finally {
      setLoading(false);
    }
  }, [user]);

  useEffect(() => {
    if (open && user) {
      load();
      setEditInstance(null);
      setIsAdding(false);
    }
  }, [open, user, load]);

  const userType = userTypes.find(ut => ut.id === user?.user_type);
  const availableServices = services.filter(s => userType?.service_ids?.includes(s.id));

  const handleEditInstance = (instance: UserServiceInstance) => {
    setEditInstance({ ...instance });
    setIsAdding(false);
  };

  const handleAddInstance = (service: BusinessService) => {
    const formatDate = (date: Date) => {
      const pad = (n: number) => n.toString().padStart(2, '0');
      return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())}T${pad(date.getHours())}:${pad(date.getMinutes())}`;
    };

    setEditInstance({
      user_id: user?.id,
      service_key: service.key,
      user_config: {},
      from_date: formatDate(new Date()),
      to_date: formatDate(new Date(Date.now() + 30 * 24 * 60 * 60 * 1000)),
      active: true,
    });
    setIsAdding(true);
  };

  const handleToggleInstanceActive = async (instance: UserServiceInstance) => {
    if (!user) return;
    setLoading(true);
    try {
      await updateUserServiceInstance(user.id, instance.id, { ...instance, active: !instance.active });
      await load();
    } catch (err: any) {
      alert(err?.message || 'Failed to toggle status');
    } finally {
      setLoading(false);
    }
  };

  // Country and city choices for a campaign's "where to show".
  const [campaignCountries, setCampaignCountries] = useState<MapCountry[]>([]);
  const [campaignCities, setCampaignCities] = useState<MapCity[]>([]);
  const campaignCountry = editInstance?.service_key === 'outsy_campaign' ? editInstance.country || '' : null;
  useEffect(() => {
    if (campaignCountry === null) return;
    if (campaignCountries.length === 0) listMapCountries().then(setCampaignCountries).catch(() => {});
    if (campaignCountry) listMapCities(campaignCountry).then(setCampaignCities).catch(() => setCampaignCities([]));
    else setCampaignCities([]);
  }, [campaignCountry]);

  const handleDeleteInstance = async (id: string) => {
    if (!user || !window.confirm('Are you sure you want to delete this instance?')) return;
    setLoading(true);
    try {
      await deleteUserServiceInstance(user.id, id);
      await load();
    } catch (err: any) {
      alert(err?.message || 'Failed to delete');
    } finally {
      setLoading(false);
    }
  };

  const handleSaveInstance = async () => {
    if (!user || !editInstance) return;
    setLoading(true);
    try {
      if (editInstance.id) {
        await updateUserServiceInstance(user.id, editInstance.id, editInstance);
      } else {
        await createUserServiceInstance(user.id, editInstance);
      }
      setEditInstance(null);
      setIsAdding(false);
      await load();
    } catch (err: any) {
      setError(err?.message || 'Failed to save');
    } finally {
      setLoading(false);
    }
  };

  const handleFieldChange = (field: string, value: any) => {
    setEditInstance(prev => {
      if (!prev) return null;
      return {
        ...prev,
        user_config: {
          ...(prev.user_config || {}),
          [field]: value
        }
      };
    });
  };

  const handleLoopFieldChange = (loopFieldName: string, index: number, fieldName: string, value: any) => {
    setEditInstance(prev => {
      if (!prev) return null;
      const userConfig = prev.user_config || {};
      const loopData = [...(userConfig[loopFieldName] || [])];
      loopData[index] = { ...loopData[index], [fieldName]: value };
      return {
        ...prev,
        user_config: { ...userConfig, [loopFieldName]: loopData }
      };
    });
  };

  const addLoopItem = (loopFieldName: string) => {
    setEditInstance(prev => {
      if (!prev) return null;
      const userConfig = prev.user_config || {};
      const loopData = [...(userConfig[loopFieldName] || []), {}];
      return {
        ...prev,
        user_config: { ...userConfig, [loopFieldName]: loopData }
      };
    });
  };

  const removeLoopItem = (loopFieldName: string, index: number) => {
    setEditInstance(prev => {
      if (!prev) return null;
      const userConfig = prev.user_config || {};
      const loopData = (userConfig[loopFieldName] || []).filter((_: any, i: number) => i !== index);
      return {
        ...prev,
        user_config: { ...userConfig, [loopFieldName]: loopData }
      };
    });
  };

  const moveLoopItem = (loopFieldName: string, index: number, direction: 'up' | 'down') => {
    setEditInstance(prev => {
      if (!prev) return null;
      const userConfig = prev.user_config || {};
      const loopData = [...(userConfig[loopFieldName] || [])];
      if (direction === 'up' && index > 0) {
        [loopData[index], loopData[index - 1]] = [loopData[index - 1], loopData[index]];
      } else if (direction === 'down' && index < loopData.length - 1) {
        [loopData[index], loopData[index + 1]] = [loopData[index + 1], loopData[index]];
      } else {
        return prev;
      }
      return {
        ...prev,
        user_config: { ...userConfig, [loopFieldName]: loopData }
      };
    });
  };

  const handleFileUpload = async (field: string, file: File, options: { loopFieldName?: string, index?: number } = {}) => {
    if (!user) return;
    const { loopFieldName, index } = options;
    const uploadKey = loopFieldName !== undefined && index !== undefined ? `${loopFieldName}-${index}-${field}` : field;

    setUploading(prev => ({ ...prev, [uploadKey]: true }));
    try {
      const optimizedFile = await new Promise<File>((resolve) => {
        const reader = new FileReader();
        reader.onload = (e) => {
          const img = new Image();
          img.onload = () => {
            const canvas = document.createElement('canvas');
            const MAX_WIDTH = 800;
            const MAX_HEIGHT = 800;
            let width = img.width;
            let height = img.height;
            if (width > height) { if (width > MAX_WIDTH) { height *= MAX_WIDTH / width; width = MAX_WIDTH; } }
            else { if (height > MAX_HEIGHT) { width *= MAX_HEIGHT / height; height = MAX_HEIGHT; } }
            canvas.width = width; canvas.height = height;
            const ctx = canvas.getContext('2d');
            ctx?.drawImage(img, 0, 0, width, height);
            canvas.toBlob((blob) => {
              if (blob) resolve(new File([blob], file.name, { type: 'image/jpeg', lastModified: Date.now() }));
              else resolve(file);
            }, 'image/jpeg', 0.8);
          };
          img.src = e.target?.result as string;
        };
        reader.readAsDataURL(file);
      });

      const { url } = await uploadUserFile(user.id, optimizedFile);
      if (loopFieldName !== undefined && index !== undefined) {
        handleLoopFieldChange(loopFieldName, index, field, url);
      } else {
        handleFieldChange(field, url);
      }
    } catch (err: any) {
      alert(err?.message || 'Upload failed');
    } finally {
      setUploading(prev => ({ ...prev, [uploadKey]: false }));
    }
  };

  const renderConfigField = (field: any, value: any, options: { loopFieldName?: string, index?: number } = {}) => {
    const { loopFieldName, index } = options;
    const uploadKey = loopFieldName !== undefined && index !== undefined ? `${loopFieldName}-${index}-${field.name}` : field.name;

    const helperText = [
      field.description,
      field.max_length ? `${(value || '').length}/${field.max_length}` : undefined
    ].filter(Boolean).join(' | ');

    if (field.type === 'upload') {
      return (
        <Box sx={{ display: 'flex', flexDirection: 'column', gap: 1 }}>
          <Box sx={{ display: 'flex', alignItems: 'center', gap: 2 }}>
            {value && <Box component="img" src={value} sx={{ width: 40, height: 40, borderRadius: 1, objectFit: 'cover' }} />}
            <Button variant="outlined" size="small" component="label" disabled={uploading[uploadKey]}>
              {uploading[uploadKey] ? 'Uploading...' : value ? 'Change' : 'Upload'}
              <input type="file" hidden accept="image/*" onChange={(e) => {
                const file = e.target.files?.[0];
                if (file) handleFileUpload(field.name, file, options);
              }} />
            </Button>
          </Box>
          {field.description && <Typography variant="caption" color="text.secondary">{field.description}</Typography>}
        </Box>
      );
    }

    if (field.type === 'text') {
      return (
        <TextField fullWidth size="small" value={value || ''}
          onChange={(e) => {
            const val = field.max_length ? e.target.value.slice(0, field.max_length) : e.target.value;
            if (loopFieldName !== undefined && index !== undefined) handleLoopFieldChange(loopFieldName, index, field.name, val);
            else handleFieldChange(field.name, val);
          }}
          helperText={helperText || undefined}
        />
      );
    }

    if (field.type === 'number') {
      return (
        <TextField fullWidth size="small" type="number" value={value ?? ''}
          onChange={(e) => {
            const val = e.target.value === '' ? '' : Number(e.target.value);
            if (loopFieldName !== undefined && index !== undefined) handleLoopFieldChange(loopFieldName, index, field.name, val);
            else handleFieldChange(field.name, val);
          }}
          helperText={field.description || undefined}
        />
      );
    }

    if (field.type === 'loop') {
      const loopData = value || [];
      return (
        <Box sx={{ display: 'flex', flexDirection: 'column', gap: 1 }}>
          <Box sx={{ display: 'flex', flexDirection: 'column', gap: 2, p: 1, border: '1px dashed #ccc', borderRadius: 1 }}>
            {loopData.map((item: any, idx: number) => (
              <Box key={idx} sx={{ p: 1.5, border: '1px solid #eee', borderRadius: 1, position: 'relative', bgcolor: 'rgba(0,0,0,0.01)' }}>
                <Box sx={{ position: 'absolute', top: 4, right: 4, display: 'flex', gap: 0.5 }}>
                  <IconButton size="small" disabled={idx === 0} onClick={() => moveLoopItem(field.name, idx, 'up')}>
                    <ArrowUpwardIcon fontSize="small" />
                  </IconButton>
                  <IconButton size="small" disabled={idx === loopData.length - 1} onClick={() => moveLoopItem(field.name, idx, 'down')}>
                    <ArrowDownwardIcon fontSize="small" />
                  </IconButton>
                  <IconButton size="small" sx={{ color: 'error.main' }} onClick={() => removeLoopItem(field.name, idx)}>
                    <DeleteIcon fontSize="small" />
                  </IconButton>
                </Box>
                <Box sx={{ display: 'flex', flexDirection: 'column', gap: 2, mt: 3 }}>
                  {(field.fields || []).map((sub: any) => (
                    <Box key={sub.name}>
                      <Typography variant="caption" color="text.secondary" sx={{ display: 'block', mb: 0.5 }}>{sub.name.replace(/_/g, ' ')}</Typography>
                      {renderConfigField(sub, item[sub.name], { loopFieldName: field.name, index: idx })}
                    </Box>
                  ))}
                </Box>
              </Box>
            ))}
            <Button startIcon={<AddIcon />} size="small" onClick={() => addLoopItem(field.name)}>Add Item</Button>
          </Box>
          {field.description && <Typography variant="caption" color="text.secondary" sx={{ ml: 1 }}>{field.description}</Typography>}
        </Box>
      );
    }

    return null;
  };

  return (
    <>
      <Dialog open={open && !editInstance} onClose={onClose} maxWidth="md" fullWidth>
        <DialogTitle>Service Instances — {user?.name}</DialogTitle>
        <DialogContent dividers>
          {loading && !availableServices.length ? (
            <Box sx={{ display: 'flex', justifyContent: 'center', py: 4 }}><CircularProgress /></Box>
          ) : error ? (
            <Alert severity="error" sx={{ mb: 2 }}>{error}</Alert>
          ) : !availableServices.length ? (
            <Typography color="text.secondary">No services available for this user type.</Typography>
          ) : (
            <Box sx={{ display: 'flex', flexDirection: 'column', gap: 2 }}>
              {availableServices.map(service => {
                const serviceInstances = instances.filter(i => i.service_key === service.key);
                const userService = userServices.find(us => us.service_id === service.id);
                const systemFields = (service.config?.system || []) as Array<any>;
                // Limit is defined in User Level config (UserServicesDialog)
                const limit = userService?.config?.system?.usage_limit ?? 1;
                const canAdd = serviceInstances.length < limit;

                const systemConfig = userService?.config?.system || {};
                const displayFields = systemFields.length > 0 
                  ? systemFields.map(sf => `${sf.name.replace(/_/g, ' ')}: ${systemConfig[sf.name] ?? '—'}`)
                  : Object.entries(systemConfig).map(([key, val]) => `${key.replace(/_/g, ' ')}: ${val ?? '—'}`);

                return (
                  <Box key={service.id} sx={{ border: '1px solid #e0e0e0', borderRadius: 2, overflow: 'hidden' }}>
                    <Box sx={{ bgcolor: 'rgba(0,0,0,0.02)', p: 2, display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
                      <Box>
                        <Typography variant="h6">{service.name}</Typography>
                        <Typography variant="caption" color="text.secondary" sx={{ textTransform: 'capitalize' }}>
                          {[
                            ...displayFields,
                            `Active: ${serviceInstances.length}`
                          ].join(' | ')}
                        </Typography>
                      </Box>
                      <Button 
                        variant="contained" 
                        size="small" 
                        startIcon={<AddIcon />} 
                        disabled={!canAdd}
                        onClick={() => handleAddInstance(service)}
                      >
                        Configure Instance
                      </Button>
                      </Box>

                      <Box sx={{ p: 2 }}>
                      {serviceInstances.length === 0 ? (
                      <Typography variant="body2" color="text.secondary" sx={{ fontStyle: 'italic' }}>No active instances configured.</Typography>
                      ) : (
                        <Table size="small">
                          <TableHead>
                            <TableRow>
                              <TableCell>From</TableCell>
                              <TableCell>To</TableCell>
                              <TableCell>Configuration</TableCell>
                              <TableCell align="center">Active</TableCell>
                              <TableCell align="right">Actions</TableCell>
                            </TableRow>
                          </TableHead>
                          <TableBody>
                            {serviceInstances.map(inst => (
                              <TableRow key={inst.id}>
                                <TableCell>{new Date(inst.from_date).toLocaleString()}</TableCell>
                                <TableCell>{new Date(inst.to_date).toLocaleString()}</TableCell>
                                <TableCell>
                                  <Typography variant="caption" sx={{ display: 'block', maxWidth: 250, overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>
                                    {JSON.stringify(inst.user_config)}
                                  </Typography>
                                </TableCell>
                                <TableCell align="center">
                                  <Switch 
                                    size="small" 
                                    checked={inst.active} 
                                    onChange={() => handleToggleInstanceActive(inst)}
                                    color="primary"
                                  />
                                </TableCell>
                                <TableCell align="right">
                                  <IconButton size="small" onClick={() => handleEditInstance(inst)}><EditIcon fontSize="small" /></IconButton>
                                  <IconButton size="small" color="error" onClick={() => handleDeleteInstance(inst.id)}><DeleteIcon fontSize="small" /></IconButton>
                                </TableCell>
                              </TableRow>
                            ))}
                          </TableBody>
                        </Table>
                      )}
                      </Box>
                      </Box>
                      );
                      })}
                      </Box>
                      )}
                      </DialogContent>
                      <DialogActions>
                      <Button onClick={onClose}>Close</Button>
                      </DialogActions>
      </Dialog>

      {/* Instance Edit Dialog */}
      <Dialog open={!!editInstance} onClose={() => setEditInstance(null)} maxWidth="sm" fullWidth>
        <DialogTitle>{isAdding ? 'Configure New Instance' : 'Edit Service Instance'} — {services.find(s => s.key === editInstance?.service_key)?.name}</DialogTitle>
        <DialogContent dividers>
          <Box sx={{ display: 'flex', gap: 2, mb: 3 }}>
            <TextField 
              fullWidth label="From Date" type="datetime-local" 
              InputLabelProps={{ shrink: true }}
              value={editInstance?.from_date || ''}
              onChange={(e) => setEditInstance(prev => prev ? ({ ...prev, from_date: e.target.value }) : null)}
            />
            <TextField 
              fullWidth label="To Date" type="datetime-local" 
              InputLabelProps={{ shrink: true }}
              value={editInstance?.to_date || ''}
              onChange={(e) => setEditInstance(prev => prev ? ({ ...prev, to_date: e.target.value }) : null)}
            />
          </Box>

          {editInstance?.service_key === 'outsy_campaign' && (
            <Box sx={{ display: 'flex', gap: 2, mb: 3 }}>
              <TextField
                select fullWidth label="Show in country"
                value={editInstance.country || ''}
                onChange={(e) => setEditInstance(prev => prev ? ({ ...prev, country: e.target.value, city: '' }) : null)}
              >
                <MenuItem value="">Everywhere</MenuItem>
                {campaignCountries.map(c => <MenuItem key={c.code} value={c.code}>{c.name}</MenuItem>)}
              </TextField>
              <TextField
                select fullWidth label="City" disabled={!editInstance.country}
                value={editInstance.city || ''}
                onChange={(e) => setEditInstance(prev => prev ? ({ ...prev, city: e.target.value }) : null)}
              >
                <MenuItem value="">Whole country</MenuItem>
                {campaignCities.map(c => <MenuItem key={c.name} value={c.name}>{c.name}</MenuItem>)}
              </TextField>
            </Box>
          )}

          <Box sx={{ mb: 3 }}>
            <FormControlLabel
              control={
                <Switch
                  checked={editInstance?.active ?? true}
                  onChange={(e) => setEditInstance(prev => prev ? ({ ...prev, active: e.target.checked }) : null)}
                  color="primary"
                />
              }
              label="Active"
            />
          </Box>

          <Box sx={{ display: 'flex', flexDirection: 'column', gap: 3 }}>
            {editInstance && services.find(s => s.key === editInstance.service_key)?.config?.fields?.map((field: any) => {
              // Only skip if it's strictly a system field (not a loop with potential user fields)
              if (field.system && field.system.length > 0 && field.type !== 'loop') return null;

              return (
                <Box key={field.name}>
                  <Typography variant="subtitle2" gutterBottom sx={{ textTransform: 'capitalize' }}>
                    {field.name.replace(/_/g, ' ')}
                  </Typography>
                  {renderConfigField(field, editInstance.user_config?.[field.name])}
                </Box>
              );
            })}
          </Box>
        </DialogContent>
        <DialogActions>
          <Button onClick={() => setEditInstance(null)}>Cancel</Button>
          <Button variant="contained" onClick={handleSaveInstance} disabled={loading}>Save Instance</Button>
        </DialogActions>
      </Dialog>
    </>
  );
}
