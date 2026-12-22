import { useState, useEffect, type SyntheticEvent } from 'react';
import { AppBar, Tabs, Tab, Badge, Box, Toolbar, Container, IconButton, Menu, MenuItem, ListItemText, Typography, Tooltip } from '@mui/material';
import PeopleIcon from '@mui/icons-material/People';
import EventIcon from '@mui/icons-material/Event';
import HandshakeIcon from '@mui/icons-material/Handshake';
import FeedbackIcon from '@mui/icons-material/Feedback';
import LogoutIcon from '@mui/icons-material/Logout';
import LanguageIcon from '@mui/icons-material/Language';
import { useTranslation } from 'react-i18next';
import { LANGUAGES, ENABLED_LANGUAGES } from '../i18n';
import { useAuth } from '../contexts/AuthContext';
import People from './People';
import Spots from './Spots';
import Pulses from './Pulses';
import Feedbacks from './Feedbacks';
import System from './System';
import Reports from './Reports';
import { listReports } from '../api/reports';
import GppMaybeIcon from '@mui/icons-material/GppMaybe';
import MapCoverage from './MapCoverage';
import { isNewArea, listMissingMapAreas } from '../api/mapCoverage';
import MapIcon from '@mui/icons-material/Map';

interface TabPanelProps {
  children: React.ReactNode;
  index: number;
  value: number;
}

function TabPanel({ children, value, index }: TabPanelProps) {
  return (
    <div hidden={value !== index}>
      {value === index && <Box sx={{ py: 3 }}>{children}</Box>}
    </div>
  );
}

import SettingsIcon from '@mui/icons-material/Settings';

const MAP_COVERAGE_TAB = 4;
const REPORTS_TAB = 6;

export default function App() {
  const [tab, setTab] = useState(() => {
    const saved = localStorage.getItem('console_tab');
    return saved ? parseInt(saved, 10) : 0;
  });
  const { t, i18n } = useTranslation();
  const { user, logout } = useAuth();
  const [langAnchor, setLangAnchor] = useState<null | HTMLElement>(null);
  // Uncovered map areas people viewed since the admin last opened Map coverage
  const [newMapAreas, setNewMapAreas] = useState(0);

  useEffect(() => {
    listMissingMapAreas()
      .then((areas) => setNewMapAreas(areas.filter(isNewArea).length))
      .catch(() => setNewMapAreas(0));
  }, []);

  // Reports waiting for a decision
  const [openReports, setOpenReports] = useState(0);
  useEffect(() => {
    listReports('open', 1, 1).then((r) => setOpenReports(r.total)).catch((err) => console.error('Failed to count reports:', err));
  }, []);

  useEffect(() => {
    document.dir = (LANGUAGES[i18n.language]?.dir as 'ltr' | 'rtl') ?? 'ltr';
  }, [i18n.language]);

  const signalleChange = (_: SyntheticEvent, newValue: number) => {
    setTab(newValue);
    if (newValue === MAP_COVERAGE_TAB) setNewMapAreas(0);
    localStorage.setItem('console_tab', newValue.toString());
  };

  const switchLanguage = (lang: string) => {
    i18n.changeLanguage(lang);
    localStorage.setItem('lang', lang);
    document.dir = (LANGUAGES[lang]?.dir as 'ltr' | 'rtl') ?? 'ltr';
    setLangAnchor(null);
  };

  return (
    <>
      <AppBar position="static">
        <Toolbar sx={{ minHeight: 48, px: 2 }}>
          <Tabs
            value={tab}
            onChange={signalleChange}
            textColor="inherit"
            variant="scrollable"
            scrollButtons="auto"
            sx={{
              flex: 1,
              '& .MuiTabs-indicator': {
                backgroundColor: '#fff',
                height: 3,
                borderRadius: '3px 3px 0 0',
              },
            }}
          >
            <Tab icon={<PeopleIcon />} iconPosition="start" label={t('nav.users')} sx={{ gap: 1 }} />
            <Tab icon={<EventIcon />} iconPosition="start" label={t('nav.activities')} sx={{ gap: 1 }} />
            <Tab icon={<HandshakeIcon />} iconPosition="start" label={t('nav.joins')} sx={{ gap: 1 }} />
            <Tab icon={<FeedbackIcon />} iconPosition="start" label={t('nav.feedbacks')} sx={{ gap: 1 }} />
            <Tab
              icon={<MapIcon />}
              iconPosition="start"
              sx={{ gap: 1 }}
              label={
                <Badge badgeContent={tab === MAP_COVERAGE_TAB ? 0 : newMapAreas} color="warning" sx={{ alignItems: 'center', '& .MuiBadge-badge': { position: 'static', transform: 'none', ml: 1 } }}>
                  {t('nav.mapCoverage', { defaultValue: 'Map coverage' })}
                </Badge>
              }
            />
            <Tab icon={<SettingsIcon />} iconPosition="start" label={t('nav.system', { defaultValue: 'System' })} sx={{ gap: 1 }} />
            <Tab
              icon={<GppMaybeIcon />}
              iconPosition="start"
              sx={{ gap: 1 }}
              label={
                <Badge badgeContent={openReports} color="error" sx={{ alignItems: 'center', '& .MuiBadge-badge': { position: 'static', transform: 'none', ml: openReports ? 1 : 0 } }}>
                  Reports
                </Badge>
              }
            />
          </Tabs>
          <IconButton color="inherit" onClick={(e) => setLangAnchor(e.currentTarget)}>
            <LanguageIcon />
          </IconButton>
          <Menu
            anchorEl={langAnchor}
            open={!!langAnchor}
            onClose={() => setLangAnchor(null)}
          >
            {Object.entries(ENABLED_LANGUAGES).map(([code, { label }]) => (
              <MenuItem
                key={code}
                selected={i18n.language === code}
                onClick={() => switchLanguage(code)}
              >
                <ListItemText>{label}</ListItemText>
              </MenuItem>
            ))}
          </Menu>
          {user && (
            <Typography variant="body2" sx={{ mx: 1, display: { xs: 'none', sm: 'block' } }}>
              {user.name}
            </Typography>
          )}
          <Tooltip title={t('auth.logout')}>
            <IconButton color="inherit" onClick={logout}>
              <LogoutIcon />
            </IconButton>
          </Tooltip>
        </Toolbar>
      </AppBar>
      <Container maxWidth="lg" sx={{ mt: 4, mb: 4 }}>
        <TabPanel value={tab} index={0}><People /></TabPanel>
        <TabPanel value={tab} index={1}><Spots /></TabPanel>
        <TabPanel value={tab} index={2}><Pulses /></TabPanel>
        <TabPanel value={tab} index={3}><Feedbacks /></TabPanel>
        <TabPanel value={tab} index={MAP_COVERAGE_TAB}><MapCoverage /></TabPanel>
        <TabPanel value={tab} index={5}><System /></TabPanel>
        <TabPanel value={tab} index={REPORTS_TAB}><Reports onCount={setOpenReports} /></TabPanel>
      </Container>
    </>
  );
}
