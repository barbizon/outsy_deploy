import { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import {
  Alert, Autocomplete, Box, Button, Checkbox, Chip, CircularProgress, Dialog, DialogActions, DialogContent,
  DialogTitle, IconButton, MenuItem, Paper, Stack, Switch, Tab, Table, TableBody, TableCell, TableContainer,
  TableHead, TableRow, Tabs, TextField, Tooltip as MuiTooltip, Typography,
} from '@mui/material';
import DeleteIcon from '@mui/icons-material/DeleteOutline';
import { useTranslation } from 'react-i18next';
import {
  buildMap, countryName, createMapSource, deleteMapSource, deleteMissingMapArea, estimateMap, formatBytes, isNewArea, listMapCities,
  listMapCountries, listMapSources, listMissingMapAreas, markMapCoverageSeen, updateMapSource, type MapCity,
  type MapCountry, type MapEstimate, type MapMissingArea, type MapSource,
} from '../api/mapCoverage';

const areaKey = (a: MapMissingArea) => a.id;

/** "Italy · Rome" */
function areaLabel(a: MapMissingArea): string {
  return [countryName(a.country), a.city].filter(Boolean).join(' · ') || '—';
}

/**
 * The map files we host, and where people looked outside all of them (they saw OpenStreetMap there).
 * A country's map takes two approvals: Build (the server cuts it out of the Protomaps world map), then
 * turning it on (phones use it from their next app start). Opening the tab marks the uncovered areas as seen.
 */
export default function MapCoverage() {
  const { t } = useTranslation();
  const [areas, setAreas] = useState<MapMissingArea[] | null>(null);
  // Areas viewed since the admin last opened this tab, worked out before marking them seen
  const [newKeys, setNewKeys] = useState<Set<string>>(new Set());
  const [maps, setMaps] = useState<MapSource[] | null>(null);
  // The build dialog: a country, and the uncovered area it was opened from (its biggest city is pre-ticked)
  const [buildFor, setBuildFor] = useState<{ country: string; area?: MapMissingArea } | null>(null);
  const [error, setError] = useState('');

  useEffect(() => {
    listMissingMapAreas()
      .then((list) => {
        setNewKeys(new Set(list.filter(isNewArea).map(areaKey)));
        markMapCoverageSeen();
        setAreas(list);
      })
      .catch((e: Error) => setError(e.message));
  }, []);

  const removeArea = (a: MapMissingArea) => {
    deleteMissingMapArea(a.id)
      .then(() => setAreas((list) => list && list.filter((x) => x.id !== a.id)))
      .catch((e: Error) => setError(e.message));
  };

  const loadMaps = useCallback(() => {
    listMapSources().then(setMaps).catch((e: Error) => setError(e.message));
  }, []);
  useEffect(loadMaps, [loadMaps]);

  // While a map builds, refresh every 10 s so its status flips to ready (or failed) by itself.
  const building = !!maps?.some((m) => m.status === 'building' || m.status === 'queued');
  useEffect(() => {
    if (!building) return;
    const timer = setInterval(loadMaps, 10_000);
    return () => clearInterval(timer);
  }, [building, loadMaps]);

  // Countries with a whole-country map (or one building) need nothing more
  const mappedCountries = useMemo(
    () => new Set((maps ?? []).filter((m) => m.country && !m.city && m.status !== 'failed').map((m) => m.country)),
    [maps],
  );

  if (error) return <Alert severity="error" onClose={() => setError('')}>{error}</Alert>;
  if (!areas || !maps) return <Box sx={{ display: 'flex', justifyContent: 'center', mt: 6 }}><CircularProgress /></Box>;

  return (
    <Box>
      <Typography variant="h5" fontWeight="bold" sx={{ mb: 1 }}>
        {t('mapCoverage.title', { defaultValue: 'Map coverage' })}
      </Typography>
      <Typography variant="body2" color="text.secondary" sx={{ mb: 3 }}>
        {t('mapCoverage.subtitle', {
          defaultValue: 'The maps phones use, and where people looked outside them (they saw OpenStreetMap there). Build maps for the big cities people look at (or a whole small country), check them, then turn them on.',
        })}
      </Typography>

      <HostedMaps maps={maps} reload={loadMaps} building={building} mappedCountries={mappedCountries}
        onBuild={(country) => setBuildFor({ country })} />

      <Typography variant="h6" fontWeight="bold" sx={{ mb: 1 }}>
        {t('mapCoverage.uncovered', { defaultValue: 'Where people looked outside our maps' })}
      </Typography>

      {areas.length === 0 ? (
        <Alert severity="success">
          {t('mapCoverage.none', { defaultValue: 'Nobody has looked outside our maps yet.' })}
        </Alert>
      ) : (
        <TableContainer component={Paper} variant="outlined">
          <Table size="small">
            <TableHead>
              <TableRow>
                <TableCell>{t('mapCoverage.area', { defaultValue: 'Country · city' })}</TableCell>
                <TableCell align="right">{t('mapCoverage.views', { defaultValue: 'views' })}</TableCell>
                <TableCell>{t('mapCoverage.firstSeen', { defaultValue: 'First seen' })}</TableCell>
                <TableCell>{t('mapCoverage.lastSeen', { defaultValue: 'Last seen' })}</TableCell>
                <TableCell />
              </TableRow>
            </TableHead>
            <TableBody>
              {areas.map((a) => (
                <TableRow key={areaKey(a)}>
                  <TableCell>
                    {areaLabel(a)}
                    {newKeys.has(areaKey(a)) && (
                      <Chip size="small" color="warning" label={t('mapCoverage.new', { defaultValue: 'New' })} sx={{ ml: 1 }} />
                    )}
                  </TableCell>
                  <TableCell align="right">{a.hits}</TableCell>
                  <TableCell>{new Date(a.first_seen).toLocaleString()}</TableCell>
                  <TableCell>{new Date(a.last_seen).toLocaleString()}</TableCell>
                  <TableCell align="right">
                    <Stack direction="row" spacing={0.5} justifyContent="flex-end" alignItems="center" flexWrap="wrap" useFlexGap>
                      {mapsForArea(a, maps).map((m) => <MapStatusChip key={m.id} map={m} withName />)}
                      {a.country && !mappedCountries.has(a.country) && (
                        <BuildButton building={building} onClick={() => setBuildFor({ country: a.country, area: a })} />
                      )}
                      <MuiTooltip title={t('mapCoverage.deleteRequest', { defaultValue: 'Delete this request' })}>
                        <IconButton size="small" onClick={() => removeArea(a)}><DeleteIcon fontSize="small" /></IconButton>
                      </MuiTooltip>
                    </Stack>
                  </TableCell>
                </TableRow>
              ))}
            </TableBody>
          </Table>
        </TableContainer>
      )}

      {buildFor && (
        <BuildDialog
          country={buildFor.country}
          fromArea={buildFor.area}
          areas={areas}
          maps={maps}
          onClose={() => setBuildFor(null)}
          onStarted={() => { setBuildFor(null); loadMaps(); }}
        />
      )}
    </Box>
  );
}

const CITY_SIZES = [25, 50, 100];
// Cities listed in the dialog; smaller ones are rarely searched and the country list has hundreds
const CITY_LIMIT = 25;

/** Times people looked outside our maps around the city. */
function cityViews(country: string, c: MapCity, areas: MapMissingArea[]): number {
  const a = areas.find((x) => x.country === country && x.city === c.name);
  return a ? a.hits : 0;
}

/**
 * First approval. Cities: tick the big cities people look at; each shows its map size (dry run).
 * Whole country: one map for all of it (fine for small countries). Build starts them one after another.
 */
function BuildDialog({ country, fromArea, areas, maps, onClose, onStarted }: {
  country: string;
  fromArea?: MapMissingArea;
  areas: MapMissingArea[];
  maps: MapSource[];
  onClose: () => void;
  onStarted: () => void;
}) {
  const { t } = useTranslation();
  const [tab, setTab] = useState<'cities' | 'country'>('cities');
  const [cities, setCities] = useState<MapCity[] | null>(null);
  const [picked, setPicked] = useState<Set<string>>(new Set());
  const [sizeKm, setSizeKm] = useState(50);
  // Dry-run sizes by "city|size" ("|0" for the whole country)
  const [estimates, setEstimates] = useState<Record<string, MapEstimate | 'error'>>({});
  const requested = useRef(new Set<string>());
  const [error, setError] = useState('');
  const [starting, setStarting] = useState(false);

  const hasMap = useMemo(
    () => new Set(maps.filter((m) => m.country === country && m.city && m.status !== 'failed').map((m) => m.city)),
    [maps, country],
  );

  useEffect(() => {
    listMapCities(country)
      .then((list) => {
        const top = list.slice(0, CITY_LIMIT);
        setCities(top);
        // Opened from a city's request: tick that city
        const inArea = fromArea && top.find((c) => c.name === fromArea.city && !hasMap.has(c.name));
        if (inArea) setPicked(new Set([inArea.name]));
        if (top.length === 0) setTab('country');
      })
      .catch((e: Error) => setError(e.message));
  }, [country, fromArea, hasMap]);

  // Size each ticked city (and the whole country when its tab is open) once
  useEffect(() => {
    const wanted = tab === 'country' ? [['', 0] as const] : [...picked].map((c) => [c, sizeKm] as const);
    for (const [city, km] of wanted) {
      const key = `${city}|${km}`;
      if (requested.current.has(key)) continue;
      requested.current.add(key);
      estimateMap(country, city, km)
        .then((est) => setEstimates((e) => ({ ...e, [key]: est })))
        .catch(() => setEstimates((e) => ({ ...e, [key]: 'error' })));
    }
  }, [tab, picked, sizeKm, country]);

  const sizeOf = (key: string) => {
    const est = estimates[key];
    if (est === 'error') return <Typography variant="caption" color="error">{t('mapCoverage.estimateFailed', { defaultValue: 'could not check' })}</Typography>;
    if (!est) return <CircularProgress size={14} />;
    return est.file_size;
  };

  const toggle = (name: string) => {
    const next = new Set(picked);
    if (next.has(name)) next.delete(name); else next.add(name);
    setPicked(next);
  };

  const start = () => {
    setStarting(true);
    const list = tab === 'cities' ? [...picked] : [];
    buildMap(country, list, tab === 'cities' ? sizeKm : 0)
      .then(onStarted)
      .catch((e: Error) => { setError(e.message); setStarting(false); });
  };

  const countryEstimate = estimates['|0'];
  const canBuild = !starting && (tab === 'cities' ? picked.size > 0 : !!countryEstimate && countryEstimate !== 'error');

  return (
    <Dialog open onClose={onClose} maxWidth="sm" fullWidth>
      <DialogTitle>
        {t('mapCoverage.buildTitle', { defaultValue: 'Build maps in {{name}}', name: countryName(country) })}
      </DialogTitle>
      <DialogContent>
        {error && <Alert severity="error" sx={{ mb: 2 }} onClose={() => setError('')}>{error}</Alert>}
        <Tabs value={tab} onChange={(_, v) => setTab(v)} sx={{ mb: 2 }}>
          <Tab value="cities" label={t('mapCoverage.tabCities', { defaultValue: 'Cities' })} disabled={cities?.length === 0} />
          <Tab value="country" label={t('mapCoverage.tabCountry', { defaultValue: 'Whole country' })} />
        </Tabs>

        {tab === 'cities' && (!cities ? <CircularProgress size={20} /> : (
          <>
            <TextField
              select size="small" sx={{ mb: 1, minWidth: 200 }}
              label={t('mapCoverage.citySize', { defaultValue: 'Area around each city' })}
              value={sizeKm} onChange={(e) => setSizeKm(Number(e.target.value))}
            >
              {CITY_SIZES.map((km) => <MenuItem key={km} value={km}>{`${km} × ${km} km`}</MenuItem>)}
            </TextField>
            <Table size="small">
              <TableHead>
                <TableRow>
                  <TableCell padding="checkbox" />
                  <TableCell>{t('mapCoverage.city', { defaultValue: 'City' })}</TableCell>
                  <TableCell align="right">{t('mapCoverage.population', { defaultValue: 'People' })}</TableCell>
                  <TableCell align="right">{t('mapCoverage.views', { defaultValue: 'views' })}</TableCell>
                  <TableCell align="right">{t('mapCoverage.mapSize', { defaultValue: 'Size' })}</TableCell>
                </TableRow>
              </TableHead>
              <TableBody>
                {cities.map((c) => {
                  const done = hasMap.has(c.name);
                  const views = cityViews(country, c, areas);
                  return (
                    <TableRow key={c.name} hover={!done} onClick={() => !done && toggle(c.name)} sx={{ cursor: done ? 'default' : 'pointer' }}>
                      <TableCell padding="checkbox">
                        <Checkbox size="small" checked={done || picked.has(c.name)} disabled={done} />
                      </TableCell>
                      <TableCell>
                        {c.name}
                        {done && <Chip size="small" label={t('mapCoverage.hasMap', { defaultValue: 'has a map' })} sx={{ ml: 1 }} />}
                      </TableCell>
                      <TableCell align="right">{c.population.toLocaleString()}</TableCell>
                      <TableCell align="right">{views ? <b>{views}</b> : '—'}</TableCell>
                      <TableCell align="right">{picked.has(c.name) ? sizeOf(`${c.name}|${sizeKm}`) : ''}</TableCell>
                    </TableRow>
                  );
                })}
              </TableBody>
            </Table>
            <Typography variant="caption" color="text.secondary" component="div" sx={{ mt: 1 }}>
              {t('mapCoverage.citiesHelp', {
                defaultValue: 'Views count the times people looked around the city. Outside the city maps phones keep using OpenStreetMap.',
              })}
            </Typography>
          </>
        ))}

        {tab === 'country' && (
          <Typography variant="body2" component="div">
            {!countryEstimate ? (
              <Stack direction="row" spacing={2} alignItems="center">
                <CircularProgress size={20} />
                <span>{t('mapCoverage.estimating', { defaultValue: 'Checking the size…' })}</span>
              </Stack>
            ) : countryEstimate === 'error' ? (
              <Alert severity="error">{t('mapCoverage.estimateFailedLong', { defaultValue: 'Could not reach the Protomaps world map.' })}</Alert>
            ) : (
              <>
                <p>{t('mapCoverage.estimateFile', { defaultValue: 'Map file on our server: {{size}}', size: countryEstimate.file_size })}</p>
                <p>{t('mapCoverage.estimateDownload', { defaultValue: 'Downloaded from Protomaps: {{size}}', size: countryEstimate.download })}</p>
              </>
            )}
          </Typography>
        )}

        <Typography variant="caption" color="text.secondary" component="div" sx={{ mt: 2 }}>
          {t('mapCoverage.estimateNext', {
            defaultValue: 'The server builds them in the background, one after another. Phones use a map only after you turn it on.',
          })}
        </Typography>
      </DialogContent>
      <DialogActions>
        <Button onClick={onClose}>{t('common.cancel', { defaultValue: 'Cancel' })}</Button>
        <Button variant="contained" disabled={!canBuild} onClick={start}
          startIcon={starting ? <CircularProgress size={16} color="inherit" /> : undefined}>
          {starting
            ? t('mapCoverage.starting', { defaultValue: 'Starting…' })
            : tab === 'cities'
            ? t('mapCoverage.buildCities', { defaultValue: 'Build {{count}} maps', count: picked.size })
            : t('mapCoverage.build', { defaultValue: 'Build' })}
        </Button>
      </DialogActions>
    </Dialog>
  );
}

const STATUS_COLOR = { queued: 'default', building: 'info', ready: 'success', failed: 'error' } as const;

/** Built maps serving a requested city: the whole country, or that city. */
function mapsForArea(a: MapMissingArea, maps: MapSource[]): MapSource[] {
  return maps.filter((m) => m.country && m.country === a.country && (!m.city || m.city === a.city));
}

/** What a hosted map covers: the whole country, the area around one city, or a file added by URL. */
function coverageLabel(m: MapSource, t: (key: string, o: { defaultValue: string; [k: string]: unknown }) => string): string {
  if (!m.country) return t('mapCoverage.coversUrl', { defaultValue: 'Added by URL' });
  if (!m.city) return t('mapCoverage.coversCountry', { defaultValue: 'Whole {{country}}', country: countryName(m.country) });
  return t('mapCoverage.coversCity', { defaultValue: 'Area around {{city}}', city: m.city });
}

/** Waiting… / Building… (spinning), Ready, In use, Failed (reason on hover). */
function MapStatusChip({ map, withName }: { map: MapSource; withName?: boolean }) {
  const { t } = useTranslation();
  const inUse = map.status === 'ready' && map.active;
  const label = inUse
    ? t('mapCoverage.status.inUse', { defaultValue: 'In use' })
    : t(`mapCoverage.status.${map.status}`, {
      defaultValue: { queued: 'Waiting…', building: 'Building…', ready: 'Ready', failed: 'Failed' }[map.status],
    });
  const working = map.status === 'building' || map.status === 'queued';
  return (
    <MuiTooltip title={map.error}>
      <Chip
        size="small"
        variant={inUse ? 'filled' : 'outlined'}
        color={STATUS_COLOR[map.status]}
        icon={working ? <CircularProgress size={12} color="inherit" /> : undefined}
        label={withName ? `${map.city || countryName(map.country)}: ${label}` : label}
      />
    </MuiTooltip>
  );
}

/** "Build map"; while maps build it spins and waits. */
function BuildButton({ building, disabled, onClick, variant = 'outlined' }: {
  building: boolean;
  disabled?: boolean;
  onClick: () => void;
  variant?: 'outlined' | 'contained';
}) {
  const { t } = useTranslation();
  return (
    <Button size="small" variant={variant} disabled={building || disabled} onClick={onClick}
      startIcon={building ? <CircularProgress size={14} color="inherit" /> : undefined}>
      {building
        ? t('mapCoverage.building', { defaultValue: 'Building…' })
        : t('mapCoverage.buildMap', { defaultValue: 'Build map' })}
    </Button>
  );
}

/**
 * The map files we host. A country map is built here (Build), checked, then turned on (In use). A map
 * hosted elsewhere is added by URL; after uploading a new file to the same URL, "New version" makes
 * phones drop their stored copy.
 */
function HostedMaps({ maps, reload, building, mappedCountries, onBuild }: {
  maps: MapSource[];
  reload: () => void;
  building: boolean;
  mappedCountries: Set<string>;
  onBuild: (country: string) => void;
}) {
  const { t } = useTranslation();
  const [countries, setCountries] = useState<MapCountry[]>([]);
  const [country, setCountry] = useState<MapCountry | null>(null);
  const [name, setName] = useState('');
  const [url, setUrl] = useState('');
  const [error, setError] = useState('');

  useEffect(() => {
    listMapCountries().then(setCountries).catch((e: Error) => setError(e.message));
  }, []);

  const run = (action: Promise<unknown>) => {
    setError('');
    action.then(reload).catch((e: Error) => setError(e.message));
  };
  const save = (m: MapSource, change: Partial<MapSource>) => {
    const next = { ...m, ...change };
    run(updateMapSource(m.id, { name: next.name, url: next.url, version: next.version, active: next.active }));
  };
  const toggle = (m: MapSource, on: boolean) => {
    // Second approval: every phone starts using the map
    const question = on
      ? t('mapCoverage.enableConfirm', { defaultValue: 'Turn on "{{name}}"? Phones use it from their next app start.', name: m.name })
      : t('mapCoverage.disableConfirm', { defaultValue: 'Turn off "{{name}}"? Phones go back to OpenStreetMap there.', name: m.name });
    if (window.confirm(question)) save(m, { active: on });
  };
  const add = () => {
    run(createMapSource({ name, url, version: 1, active: true }).then(() => { setName(''); setUrl(''); }));
  };
  const remove = (m: MapSource) => {
    if (window.confirm(t('mapCoverage.deleteConfirm', { defaultValue: 'Remove "{{name}}"? Phones will use OpenStreetMap there.', name: m.name }))) {
      run(deleteMapSource(m.id));
    }
  };

  return (
    <Box sx={{ mb: 4 }}>
      <Typography variant="h6" fontWeight="bold" sx={{ mb: 1 }}>
        {t('mapCoverage.hosted', { defaultValue: 'Maps we host' })}
      </Typography>
      {error && <Alert severity="error" sx={{ mb: 2 }} onClose={() => setError('')}>{error}</Alert>}
      <TableContainer component={Paper} variant="outlined" sx={{ mb: 2 }}>
        <Table size="small">
          <TableHead>
            <TableRow>
              <TableCell>{t('mapCoverage.mapName', { defaultValue: 'Name' })}</TableCell>
              <TableCell>{t('mapCoverage.mapCovers', { defaultValue: 'Covers' })}</TableCell>
              <TableCell>{t('mapCoverage.mapStatus', { defaultValue: 'Status' })}</TableCell>
              <TableCell align="right">{t('mapCoverage.mapSize', { defaultValue: 'Size' })}</TableCell>
              <TableCell>{t('mapCoverage.mapUrl', { defaultValue: 'File URL' })}</TableCell>
              <TableCell>{t('mapCoverage.mapActive', { defaultValue: 'In use' })}</TableCell>
              <TableCell />
            </TableRow>
          </TableHead>
          <TableBody>
            {maps.length === 0 && (
              <TableRow>
                <TableCell colSpan={7}>
                  {t('mapCoverage.noMaps', { defaultValue: 'No maps yet: phones use OpenStreetMap everywhere.' })}
                </TableCell>
              </TableRow>
            )}
            {maps.map((m) => (
              <TableRow key={m.id}>
                <TableCell>{m.name}</TableCell>
                <TableCell>{coverageLabel(m, t)}</TableCell>
                <TableCell><MapStatusChip map={m} /></TableCell>
                <TableCell align="right">{m.size_bytes ? formatBytes(m.size_bytes) : '—'}</TableCell>
                <TableCell sx={{ wordBreak: 'break-all', fontSize: 12 }}>{m.url}</TableCell>
                <TableCell>
                  <Switch size="small" checked={m.active} disabled={m.status !== 'ready'} onChange={(e) => toggle(m, e.target.checked)} />
                </TableCell>
                <TableCell align="right" sx={{ whiteSpace: 'nowrap' }}>
                  {!m.country && (
                    <Button size="small" onClick={() => save(m, { version: m.version + 1 })}>
                      {t('mapCoverage.newVersion', { defaultValue: 'New version' })}
                    </Button>
                  )}
                  {m.status !== 'building' && m.status !== 'queued' && (
                    <MuiTooltip title={t('mapCoverage.remove', { defaultValue: 'Remove' })}>
                      <IconButton size="small" onClick={() => remove(m)}><DeleteIcon fontSize="small" /></IconButton>
                    </MuiTooltip>
                  )}
                </TableCell>
              </TableRow>
            ))}
          </TableBody>
        </Table>
      </TableContainer>

      <Stack direction={{ xs: 'column', sm: 'row' }} spacing={1} sx={{ mb: 1 }}>
        <Autocomplete
          size="small"
          sx={{ minWidth: 260 }}
          options={countries.filter((c) => !mappedCountries.has(c.code))}
          getOptionLabel={(c) => c.name}
          value={country}
          onChange={(_, c) => setCountry(c)}
          renderInput={(params) => <TextField {...params} label={t('mapCoverage.country', { defaultValue: 'Country' })} />}
        />
        <BuildButton variant="contained" building={building} disabled={!country} onClick={() => country && onBuild(country.code)} />
        {building && (
          <Typography variant="body2" color="text.secondary" sx={{ alignSelf: 'center' }}>
            {t('mapCoverage.oneAtATime', { defaultValue: 'Maps are building; the next batch can start when they finish.' })}
          </Typography>
        )}
      </Stack>
      <Typography variant="caption" color="text.secondary" component="div" sx={{ mb: 1 }}>
        {t('mapCoverage.byUrlHelp', { defaultValue: 'Or add a map file hosted elsewhere:' })}
      </Typography>
      <Stack direction={{ xs: 'column', sm: 'row' }} spacing={1}>
        <TextField size="small" label={t('mapCoverage.mapName', { defaultValue: 'Name' })} placeholder="Italy"
          value={name} onChange={(e) => setName(e.target.value)} />
        <TextField size="small" label={t('mapCoverage.mapUrl', { defaultValue: 'File URL' })}
          placeholder="https://maps.example.com/italy.pmtiles" value={url} onChange={(e) => setUrl(e.target.value)}
          sx={{ flex: 1 }} />
        <Button variant="outlined" disabled={!name.trim() || !url.trim()} onClick={add}>
          {t('mapCoverage.addMap', { defaultValue: 'Add map' })}
        </Button>
      </Stack>
    </Box>
  );
}
