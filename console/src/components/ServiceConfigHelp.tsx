import {
  Box, Typography, Dialog, DialogTitle, DialogContent, DialogActions, Button,
  Table, TableBody, TableCell, TableHead, TableRow,
} from '@mui/material';
import { useTranslation } from 'react-i18next';

const EXAMPLE = `{
  "fields": [
    { "name": "marker_url", "type": "upload", "description": "Your marker image" },
    { "name": "caption", "type": "text", "max_length": 15 },
    {
      "name": "steps",
      "type": "loop",
      "fields": [
        { "name": "step_title", "type": "text" },
        { "name": "step_image", "type": "upload" }
      ]
    }
  ],
  "system": [
    { "name": "usage_limit", "type": "number", "description": "How many the user may have" }
  ]
}`;

const PROPERTIES: [string, string][] = [
  ['name', 'The key the value is saved under. Shown as the label, with _ as spaces. Required.'],
  ['type', 'text, number, upload or loop. Required.'],
  ['description', 'Hint shown under the field.'],
  ['max_length', 'Text only: longest value allowed; shows a counter.'],
  ['fields', 'Loop only: the fields of each item.'],
];

const TYPES: [string, string][] = [
  ['text', 'One line of text.'],
  ['number', 'A number.'],
  ['upload', 'An image. It is resized to 800 px and saved as a link.'],
  ['loop', 'A list the user can add items to; each item has its own fields.'],
];

const code = { fontFamily: 'monospace', fontSize: '0.8rem' };

function Rows({ rows }: { rows: [string, string][] }) {
  return (
    <TableBody>
      {rows.map(([key, text]) => (
        <TableRow key={key}>
          <TableCell sx={{ ...code, whiteSpace: 'nowrap', verticalAlign: 'top' }}>{key}</TableCell>
          <TableCell>{text}</TableCell>
        </TableRow>
      ))}
    </TableBody>
  );
}

/** How to write a service config: opened from the info icon next to the config field. */
export default function ServiceConfigHelp({ open, onClose }: { open: boolean; onClose: () => void }) {
  const { t } = useTranslation();
  return (
    <Dialog open={open} onClose={onClose} maxWidth="md" fullWidth>
      <DialogTitle>{t('businessServices.configHelpTitle')}</DialogTitle>
      <DialogContent dividers sx={{ '& h6': { mt: 2.5, mb: 0.5 }, '& h6:first-of-type': { mt: 0 } }}>
        <Typography variant="h6">What the config does</Typography>
        <Typography variant="body2">
          It describes two forms. <b>fields</b> is what is filled in for each instance of the service (People → Service
          instances). <b>system</b> is the limits you set per user (People → Configure services). Leave the config
          empty for a service that needs neither.
        </Typography>

        <Typography variant="h6">Example</Typography>
        <Box component="pre" sx={{ ...code, m: 0, p: 1.5, bgcolor: 'grey.100', borderRadius: 1, overflowX: 'auto' }}>{EXAMPLE}</Box>

        <Typography variant="h6">A field</Typography>
        <Table size="small">
          <TableHead><TableRow><TableCell>Property</TableCell><TableCell>Meaning</TableCell></TableRow></TableHead>
          <Rows rows={PROPERTIES} />
        </Table>

        <Typography variant="h6">Field types</Typography>
        <Table size="small">
          <TableHead><TableRow><TableCell>Type</TableCell><TableCell>The form shows</TableCell></TableRow></TableHead>
          <Rows rows={TYPES} />
        </Table>

        <Typography variant="h6">Limits (system)</Typography>
        <Typography variant="body2" component="div">
          <ul style={{ margin: 0, paddingLeft: 20 }}>
            <li><code>usage_limit</code> is the only limit the console enforces: how many instances a user may have. Not set means 1.</li>
            <li>Any other system value is saved and sent to the app with the user's instances; it does nothing until the app uses it.</li>
            <li>A field can carry its own <code>system</code> list. Those limits are then set per user too.</li>
          </ul>
        </Typography>

        <Typography variant="h6">After saving</Typography>
        <Typography variant="body2" component="div">
          <ol style={{ margin: 0, paddingLeft: 20 }}>
            <li>User types: tick the service for the types that get it.</li>
            <li>People → Configure services: set the limits for a user.</li>
            <li>People → Service instances: add an instance, fill the fields, set its dates and Active.</li>
          </ol>
        </Typography>

        <Typography variant="h6">Rules</Typography>
        <Typography variant="body2" component="div">
          <ul style={{ margin: 0, paddingLeft: 20 }}>
            <li>It must be valid JSON: double quotes, no comma after the last item.</li>
            <li>Renaming a <code>name</code> hides the values already saved under the old one. Add fields freely; rename or remove only before the service is in use.</li>
            <li>The app acts on the service <b>key</b>, not on the config. Today only <code>custom_marker</code> does something on the map, and it reads <code>marker_url</code>, <code>caption</code> and <code>usage_limit</code> by exactly these names.</li>
            <li>A <code>"service"</code> line, as in older configs, is a note only; nothing reads it.</li>
          </ul>
        </Typography>
      </DialogContent>
      <DialogActions>
        <Button onClick={onClose}>{t('common.close')}</Button>
      </DialogActions>
    </Dialog>
  );
}
