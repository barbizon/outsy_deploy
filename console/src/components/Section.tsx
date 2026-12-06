import type { ReactNode } from 'react';
import { Paper, Stack, Typography } from '@mui/material';

/** A framed group of settings inside a System tab: a title, one line on what it is for, the fields. */
export default function Section({ title, about, children }: { title: string; about?: string; children: ReactNode }) {
  return (
    <Paper variant="outlined" sx={{ p: 2.5 }}>
      <Typography variant="subtitle1" fontWeight="bold">{title}</Typography>
      {about && <Typography variant="body2" color="text.secondary">{about}</Typography>}
      <Stack spacing={2.5} sx={{ mt: 2 }}>{children}</Stack>
    </Paper>
  );
}
