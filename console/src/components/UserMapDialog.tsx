import { useState, useEffect, useCallback, useMemo } from 'react';
import {
  Dialog, DialogTitle, DialogContent, DialogActions,
  Button, Box, Typography, CircularProgress, Alert,
  Slider, Chip,
} from '@mui/material';
import { MapContainer, TileLayer, Marker, Popup, Circle, useMapEvents } from 'react-leaflet';
import L from 'leaflet';
import 'leaflet/dist/leaflet.css';
import { useTranslation } from 'react-i18next';
import { getNearbySpots, getSignalsForPerson } from '../api/person';
import type { PersonListItem, SpotListItem } from '../types';

// --- CSS for Mobile-style Pins ---
const markerStyles = `
  .person-pin {
    width: 32px; height: 32px; position: relative;
  }
  .person-pin .pin-body {
    width: 32px; height: 32px; border-radius: 50% 50% 50% 0;
    background: #EF4444; 
    transform: rotate(-45deg);
    box-shadow: 0 4px 8px rgba(0,0,0,0.35);
    display: flex; align-items: center; justify-content: center;
    border: 2px solid #fff;
    box-sizing: border-box;
  }
  .person-pin .pin-inner {
    width: 10px; height: 10px; border-radius: 50%;
    background: #fff;
    transform: rotate(45deg);
  }

  .activity-pin {
    width: 32px; height: 32px; position: relative;
    cursor: pointer;
  }
  .activity-pin .pin-body {
    width: 32px; height: 32px; border-radius: 50% 50% 50% 0;
    background: #1B73E8;
    transform: rotate(-45deg);
    box-shadow: 0 4px 8px rgba(0,0,0,0.3);
    display: flex; align-items: center; justify-content: center;
    border: 2px solid #fff;
    box-sizing: border-box;
  }
  .activity-pin .pin-inner {
    width: 10px; height: 10px; border-radius: 50%;
    background: #fff;
    transform: rotate(45deg);
  }
  .activity-pin .pin-pulse {
    position: absolute; top: 50%; left: 50%;
    width: 36px; height: 36px; margin: -18px 0 0 -18px;
    border-radius: 50%;
    background: rgba(27,115,232,0.2);
    animation: pin-pulse 2s ease-out infinite;
  }
  @keyframes pin-pulse {
    0% { transform: scale(0.5); opacity: 1; }
    100% { transform: scale(2.2); opacity: 0; }
  }
  .activity-pin .pin-body.joined {
    background: #9E9E9E;
  }
  .activity-pin .pin-body.future {
    background: #0288D1;
  }
  .activity-pin .pin-pulse.future {
    background: rgba(2,136,209,0.2);
  }
  .activity-pin .pin-body.offline {
    background: #B0BEC5;
  }
  .activity-pin .pin-pulse.offline {
    background: rgba(176,190,197,0.2);
  }
  .pin-badge {
    position: absolute; top: -6px; left: -10px;
    width: 22px; height: 22px; border-radius: 50%;
    background: #10B981; color: #fff; display: flex; align-items: center; justify-content: center;
    box-shadow: 0 2px 5px rgba(0,0,0,0.3);
    border: 1.5px solid #fff;
    z-index: 10; font-size: 14px;
  }
`;

// Helper to check if spot is online (mimics mobile logic)
function isSpotOnlineNow(t: SpotListItem): boolean {
  const now = new Date();
  if (t.activity_type === "static") {
    if (!t.event_start || !t.event_end) return false;
    const start = new Date(t.event_start);
    const end = new Date(t.event_end);
    return now >= start && now <= end;
  }
  // moving — check working_hours for today
  if (!t.working_hours) return false;
  const dayNames = ["sunday", "monday", "tuesday", "wednesday", "thursday", "friday", "saturday"];
  const todayDay = dayNames[now.getDay()];
  const entry = t.working_hours[todayDay];
  if (!entry) return false;
  const nowHHMM = `${String(now.getHours()).padStart(2, "0")}:${String(now.getMinutes()).padStart(2, "0")}`;
  return nowHHMM >= entry.start && nowHHMM <= entry.end;
}

// Helper component to handle map clicks
function MapClickHandler({ onClick }: { onClick: (lat: number, lng: number) => void }) {
  useMapEvents({
    click(e) {
      onClick(e.latlng.lat, e.latlng.lng);
    },
  });
  return null;
}

interface Props {
  open: boolean;
  user: PersonListItem | null;
  onClose: () => void;
}

export default function UserMapDialog({ open, user, onClose }: Props) {
  const { t } = useTranslation();
  const [spots, setSpots] = useState<SpotListItem[]>([]);
  const [joinedSpotIds, setJoinedSpotIds] = useState<Set<string>>(new Set());
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState('');
  const [radiusKm, setRadiusKm] = useState(3);
  const [pendingRadius, setPendingRadius] = useState(3);
  
  // Simulated user position (Tel Aviv center by default)
  const [userPos, setUserPos] = useState<[number, number]>([32.0853, 34.7818]);

  const fetchNearby = useCallback(async () => {
    if (!user) return;
    setLoading(true);
    setError('');
    try {
      const [spotsData, signalsData] = await Promise.all([
        getNearbySpots(userPos[0], userPos[1], radiusKm, true, 1, 100, user.id),
        getSignalsForPerson(user.id),
      ]);
      setSpots(spotsData.spots as any[] ?? []);
      setJoinedSpotIds(new Set((signalsData ?? []).map((s) => s.spot_id)));
    } catch (err: any) {
      setError(err?.message || 'Failed to fetch spots');
    } finally {
      setLoading(false);
    }
  }, [user, radiusKm, userPos]);

  useEffect(() => {
    if (open && user) {
      fetchNearby();
    }
  }, [open, user, fetchNearby]);

  useEffect(() => {
    if (open) {
      setPendingRadius(radiusKm);
    }
  }, [open, radiusKm]);

  const signalApplyRadius = () => {
    setRadiusKm(pendingRadius);
  };

  const signalMapClick = (lat: number, lng: number) => {
    setUserPos([lat, lng]);
  };

  // --- Memoized Icons (Mobile Style) ---
  const personIcon = useMemo(() => L.divIcon({
    html: '<div class="person-pin"><div class="pin-body"><div class="pin-inner"></div></div></div>',
    iconSize: [36, 36],
    iconAnchor: [18, 36],
    className: '',
  }), []);

  const getSpotIcon = useCallback((spot: SpotListItem) => {
    const isJoined = joinedSpotIds.has(spot.id);
    const isOnline = isSpotOnlineNow(spot);
    const isFuture = spot.event_start && new Date(spot.event_start) > new Date();

    const pulseSvg = '<svg viewBox="0 0 512 512" width="14" height="14" fill="white" style="display:block;"><path d="M432 256h-54.14l-42.53-111.45a24 24 0 00-44.52-.45L232.1 364.55l-33.15-88a24 24 0 00-44.13-1.66L115.34 368H80a16 16 0 000 32h51.34a24 24 0 0022.07-14.46l40.33-93.61 36.3 96.64a24 24 0 0044.82-.62L333.56 165l28 73.34A24 24 0 00384 254h48a16 16 0 000-32z"/></svg>';
    const badgeHtml = isJoined ? `<div class="pin-badge">${pulseSvg}</div>` : '';

    let bodyClass = '';
    let pulseHtml = '<div class="pin-pulse"></div>';

    if (isJoined) {
      bodyClass = 'joined';
      pulseHtml = '';
    } else if (isFuture) {
      const futureBadge = '<div class="pin-badge" style="background:#0288D1; font-size:12px;">\u231B</div>';
      return L.divIcon({
        html: `<div class="activity-pin">${futureBadge}<div class="pin-pulse future"></div><div class="pin-body future"><div class="pin-inner"></div></div></div>`,
        iconSize: [32, 32], iconAnchor: [16, 16], className: '',
      });
    } else if (!isOnline) {
      bodyClass = 'offline';
      pulseHtml = '<div class="pin-pulse offline"></div>';
    }

    return L.divIcon({
      html: `<div class="activity-pin">${badgeHtml}${pulseHtml}<div class="pin-body ${bodyClass}"><div class="pin-inner"></div></div></div>`,
      iconSize: [32, 32], iconAnchor: [16, 16], className: '',
    });
  }, [joinedSpotIds]);

  return (
    <Dialog open={open} onClose={onClose} maxWidth="md" fullWidth>
      <style>{markerStyles}</style>
      <DialogTitle sx={{ fontWeight: 'bold', display: 'flex', alignItems: 'center', justifyContent: 'space-between' }}>
        <Box>
          {t('users.mapViewTitle')} — {user?.name || user?.email}
        </Box>
        <Box sx={{ minWidth: 350, px: 2, display: 'flex', alignItems: 'center', gap: 2 }}>
          <Typography variant="caption" sx={{ whiteSpace: 'nowrap', minWidth: 80 }}>{t('users.radius', { count: pendingRadius })}</Typography>
          <Slider
            value={pendingRadius}
            min={1}
            max={50}
            step={1}
            size="small"
            onChange={(_, v) => setPendingRadius(v as number)}
            sx={{ flex: 1 }}
          />
          <Button 
            size="small" 
            variant="contained" 
            onClick={signalApplyRadius}
            disabled={pendingRadius === radiusKm || loading}
            sx={{ height: 30, textTransform: 'none' }}
          >
            {t('users.apply')}
          </Button>
        </Box>
      </DialogTitle>
      <DialogContent dividers sx={{ p: 0, height: 500, position: 'relative' }}>
        {loading && (
          <Box sx={{
            position: 'absolute', top: 0, left: 0, right: 0, bottom: 0,
            zIndex: 1000, display: 'flex', alignItems: 'center', justifyContent: 'center',
            bgcolor: 'rgba(255,255,255,0.7)'
          }}>
            <CircularProgress />
          </Box>
        )}
        
        {error && <Alert severity="error" sx={{ position: 'absolute', top: 10, left: 10, zIndex: 1000, right: 10 }}>{error}</Alert>}

        <MapContainer
          center={userPos}
          zoom={13}
          style={{ height: '100%', width: '100%' }}
        >
          <TileLayer
            attribution='&copy; <a href="https://www.openstreetmap.org/copyright">OpenStreetMap</a> contributors'
            url="https://{s}.tile.openstreetmap.org/{z}/{x}/{y}.png"
          />
          
          <MapClickHandler onClick={signalMapClick} />

          <Circle
            center={userPos}
            radius={radiusKm * 1000}
            pathOptions={{
              color: '#1B73E8',
              fillColor: '#1B73E8',
              fillOpacity: 0.08,
              weight: 1.5,
            }}
          />

          <Marker position={userPos} icon={personIcon}>
            <Popup>
              <Typography variant="subtitle2"><b>{user?.name}</b> ({t('users.you')})</Typography>
              <Typography variant="caption">{t('users.simulatedLocation')}</Typography>
              <Typography variant="caption" display="block" color="text.secondary">
                {userPos[0].toFixed(4)}, {userPos[1].toFixed(4)}
              </Typography>
            </Popup>
          </Marker>

          {spots.map((spot) => (
            spot.lat != null && spot.lng != null && (
              <Marker key={spot.id} position={[spot.lat, spot.lng]} icon={getSpotIcon(spot)}>
                <Popup>
                  <Box sx={{ minWidth: 150 }}>
                    <Typography variant="subtitle2" fontWeight="bold">{spot.title || spot.name}</Typography>
                    <Typography variant="body2" color="text.secondary" gutterBottom>
                      {spot.name}
                    </Typography>
                    {spot.photo_url && (
                      <Box component="img" src={spot.photo_url} sx={{ width: '100%', height: 80, objectFit: 'cover', borderRadius: 1, mb: 1 }} />
                    )}
                    <Typography variant="caption" display="block">
                      {spot.active ? t('activities.active') : t('activities.inactive')}
                    </Typography>
                  </Box>
                </Popup>
              </Marker>
            )
          ))}
        </MapContainer>
      </DialogContent>
      <DialogActions>
        <Box sx={{ flex: 1, px: 2, display: 'flex', alignItems: 'center', gap: 2 }}>
          <Chip 
            label={t('users.spotsFound', { count: spots.length })} 
            size="small" 
            color="primary" 
            variant="outlined" 
            sx={{ fontWeight: 'bold' }} 
          />
          <Typography variant="caption" sx={{ color: 'text.secondary' }}>
            {t('users.mapHint')}
          </Typography>
        </Box>
        <Button onClick={onClose}>{t('common.close')}</Button>
      </DialogActions>
    </Dialog>
  );
}