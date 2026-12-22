import { useState } from 'react';
import {
  Box, Typography, Tabs, Tab, Paper, Table, TableBody,
  TableCell, TableContainer, TableHead, TableRow,
  Checkbox, Button, Alert,
} from '@mui/material';
import { useTranslation } from 'react-i18next';
import LanguageIcon from '@mui/icons-material/Language';
import HandshakeIcon from '@mui/icons-material/Handshake';
import CategoryIcon from '@mui/icons-material/Category';
import { LANGUAGES } from '../i18n';
import BusinessServices from './BusinessServices';
import UserTypes from './UserTypes';
import NotificationLimits from './NotificationLimits';
import NotificationsIcon from '@mui/icons-material/Notifications';
import LoginCodes from './LoginCodes';
import SafetySettings from './SafetySettings';
import GppGoodIcon from '@mui/icons-material/GppGood';
import PasswordIcon from '@mui/icons-material/Password';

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

export default function System() {
  const { t } = useTranslation();
  const [tab, setTab] = useState(0);
  const [langs, setLangs] = useState(LANGUAGES);
  const [saved, setSaved] = useState(false);

  const toggleLang = (code: string) => {
    // Don't allow disabling the current language if it's the only one
    const enabledCount = Object.values(langs).filter(l => l.enabled).length;
    if (langs[code].enabled && enabledCount <= 1) {
      return;
    }

    setLangs({
      ...langs,
      [code]: { ...langs[code], enabled: !langs[code].enabled }
    });
    setSaved(false);
  };

  const handleSave = () => {
    localStorage.setItem('managed_languages', JSON.stringify(langs));
    setSaved(true);
    // Reload to apply changes across the app
    setTimeout(() => window.location.reload(), 1000);
  };

  return (
    <Box>
      <Typography variant="h5" fontWeight="bold" sx={{ mb: 2 }}>
        {t('system.title', { defaultValue: 'System Settings' })}
      </Typography>

      <Paper variant="outlined" sx={{ width: '100%' }}>
        <Tabs
          value={tab}
          onChange={(_, v) => setTab(v)}
          sx={{ borderBottom: 1, borderColor: 'divider', px: 2, pt: 1 }}
        >
          <Tab 
            icon={<LanguageIcon />} 
            iconPosition="start" 
            label={t('system.languages', { defaultValue: 'Languages' })} 
          />
          <Tab 
            icon={<CategoryIcon />} 
            iconPosition="start" 
            label={t('nav.userTypes', { defaultValue: 'User Types' })} 
          />
          <Tab 
            icon={<HandshakeIcon />} 
            iconPosition="start" 
            label={t('nav.businessServices', { defaultValue: 'Services' })} 
          />
          <Tab
            icon={<NotificationsIcon />}
            iconPosition="start"
            label={t('system.notifications', { defaultValue: 'Notifications' })}
          />
          <Tab icon={<PasswordIcon />} iconPosition="start" label="Login codes & email" />
          <Tab icon={<GppGoodIcon />} iconPosition="start" label="Safety" />
        </Tabs>

        <TabPanel value={tab} index={0}>
          <Box sx={{ px: 3 }}>
            {saved && (
              <Alert severity="success" sx={{ mb: 2 }}>
                {t('system.saveSuccess', { defaultValue: 'Settings saved successfully. Reloading...' })}
              </Alert>
            )}
            
            <TableContainer component={Paper} variant="outlined">
              <Table size="small">
                <TableHead>
                  <TableRow>
                    <TableCell>{t('system.enabled', { defaultValue: 'Enabled' })}</TableCell>
                    <TableCell>{t('system.code', { defaultValue: 'Code' })}</TableCell>
                    <TableCell>{t('system.language', { defaultValue: 'Language' })}</TableCell>
                    <TableCell>{t('system.direction', { defaultValue: 'Direction' })}</TableCell>
                  </TableRow>
                </TableHead>
                <TableBody>
                  {Object.entries(langs).map(([code, cfg]) => (
                    <TableRow key={code} hover>
                      <TableCell>
                        <Checkbox
                          checked={cfg.enabled}
                          onChange={() => toggleLang(code)}
                          size="small"
                        />
                      </TableCell>
                      <TableCell><code>{code}</code></TableCell>
                      <TableCell>{cfg.label}</TableCell>
                      <TableCell>{cfg.dir.toUpperCase()}</TableCell>
                    </TableRow>
                  ))}
                </TableBody>
              </Table>
            </TableContainer>

            <Box sx={{ mt: 3, display: 'flex', justifyContent: 'flex-end' }}>
              <Button variant="contained" onClick={handleSave}>
                {t('common.save')}
              </Button>
            </Box>
          </Box>
        </TabPanel>

        <TabPanel value={tab} index={1}>
          <Box sx={{ px: 3 }}>
            <UserTypes />
          </Box>
        </TabPanel>

        <TabPanel value={tab} index={2}>
          <Box sx={{ px: 3 }}>
            <BusinessServices />
          </Box>
        </TabPanel>

        <TabPanel value={tab} index={3}>
          <Box sx={{ px: 3 }}>
            <NotificationLimits />
          </Box>
        </TabPanel>

        <TabPanel value={tab} index={4}>
          <Box sx={{ px: 3 }}>
            <LoginCodes />
          </Box>
        </TabPanel>

        <TabPanel value={tab} index={5}>
          <Box sx={{ px: 3 }}>
            <SafetySettings />
          </Box>
        </TabPanel>
      </Paper>
    </Box>
  );
}
