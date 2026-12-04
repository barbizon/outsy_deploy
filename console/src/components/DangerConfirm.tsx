import { useState, useEffect } from 'react';
import {
  Dialog, DialogTitle, DialogContent, DialogActions,
  Button, Typography, Box,
} from '@mui/material';
import { useTranslation } from 'react-i18next';

interface DangerConfirmProps {
  open: boolean;
  title: string;
  message: string;
  confirmLabel?: string;
  onConfirm: () => void;
  onCancel: () => void;
}

export default function DangerConfirm({
  open,
  title,
  message,
  confirmLabel,
  onConfirm,
  onCancel,
}: DangerConfirmProps) {
  const { t } = useTranslation();
  const [countdown, setCountdown] = useState(2);
  const finalConfirmLabel = confirmLabel || t('common.delete');

  useEffect(() => {
    if (!open) return;
    setCountdown(2);
    const interval = setInterval(() => {
      setCountdown((c) => {
        if (c <= 1) { clearInterval(interval); return 0; }
        return c - 1;
      });
    }, 1000);
    return () => clearInterval(interval);
  }, [open]);

  return (
    <Dialog
      open={open}
      onClose={onCancel}
      maxWidth="xs"
      fullWidth
      PaperProps={{
        sx: {
          border: '2px solid #d32f2f',
          borderRadius: 3,
          background: 'linear-gradient(160deg, #1a0000 0%, #2d0000 100%)',
          color: '#fff',
          animation: open ? 'dangerShake 0.4s ease-in-out' : 'none',
          '@keyframes dangerShake': {
            '0%':   { transform: 'translateX(0)' },
            '15%':  { transform: 'translateX(-8px) rotate(-1deg)' },
            '30%':  { transform: 'translateX(8px) rotate(1deg)' },
            '45%':  { transform: 'translateX(-6px) rotate(-0.5deg)' },
            '60%':  { transform: 'translateX(6px) rotate(0.5deg)' },
            '75%':  { transform: 'translateX(-3px)' },
            '90%':  { transform: 'translateX(3px)' },
            '100%': { transform: 'translateX(0)' },
          },
        },
      }}
    >
      <DialogTitle sx={{ textAlign: 'center', pb: 0 }}>
        <Box sx={{ fontSize: '5rem', lineHeight: 1, mb: 1, filter: 'drop-shadow(0 0 12px #ff1100)' }}>
          👿
        </Box>
        <Typography variant="h6" sx={{ color: '#ff4444', fontWeight: 'bold', letterSpacing: 1 }}>
          {title}
        </Typography>
      </DialogTitle>

      <DialogContent sx={{ textAlign: 'center', pt: 2 }}>
        <Typography variant="body1" sx={{ color: '#ffcccc', mb: 1.5 }}>
          {message}
        </Typography>
        <Box sx={{
          display: 'inline-block',
          px: 2, py: 0.5,
          borderRadius: 1,
          background: 'rgba(211,47,47,0.25)',
          border: '1px solid #d32f2f',
        }}>
          <Typography variant="caption" sx={{ color: '#ff6666', fontWeight: 'bold', textTransform: 'uppercase', letterSpacing: 1 }}>
            ⚠ {t('common.undoneWarning')}
          </Typography>
        </Box>
      </DialogContent>

      <DialogActions sx={{ justifyContent: 'center', gap: 2, pb: 3 }}>
        <Button
          variant="outlined"
          onClick={onCancel}
          sx={{ color: '#aaa', borderColor: '#555', '&:hover': { borderColor: '#aaa', color: '#fff' } }}
        >
          {t('common.cancel')}
        </Button>
        <Button
          variant="contained"
          disabled={countdown > 0}
          onClick={onConfirm}
          sx={{
            bgcolor: '#d32f2f',
            '&:hover': { bgcolor: '#b71c1c' },
            '&.Mui-disabled': { bgcolor: '#6b1414', color: '#888' },
            fontWeight: 'bold',
            minWidth: 130,
          }}
        >
          {countdown > 0 ? t('common.wait', { seconds: countdown }) : finalConfirmLabel}
        </Button>
      </DialogActions>
    </Dialog>
  );
}
