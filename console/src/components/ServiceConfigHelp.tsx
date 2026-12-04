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

const PROPERTIES: [string, string, string][] = [
  ['name', 'Always', 'The key the value is saved under. Also the label on the form, with _ shown as spaces.'],
  ['type', 'Always', 'What the form shows for this field: one of the four types in the next table.'],
  ['description', 'Optional', 'Hint shown under the field.'],
  ['max_length', 'Optional, text only', 'Longest text allowed; the form shows a counter.'],
  ['fields', 'Always for a loop', 'The fields each item of the list has.'],
];

const TYPES: [string, string, string][] = [
  ['text', 'A one-line text box.', '"Summer sale"'],
  ['number', 'A box that takes digits only.', '3'],
  ['upload', 'A "choose image" button with a preview. The image is shrunk to fit 800 px and stored on the server.', 'The link to the image'],
  ['loop', 'A list with an "add" button. Each item is a small form made of the loop\'s own fields. Use it for anything repeated, like the slides of a campaign.', 'A list of items'],
];

const code = { fontFamily: 'monospace', fontSize: '0.8rem' };

function Rows({ rows }: { rows: [string, string, string][] }) {
  return (
    <TableBody>
      {rows.map(([key, second, third]) => (
        <TableRow key={key}>
          <TableCell sx={{ ...code, whiteSpace: 'nowrap', verticalAlign: 'top' }}>{key}</TableCell>
          <TableCell sx={{ verticalAlign: 'top' }}>{second}</TableCell>
          <TableCell sx={{ verticalAlign: 'top' }}>{third}</TableCell>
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
          <TableHead><TableRow><TableCell>Property</TableCell><TableCell>Needed</TableCell><TableCell>Meaning</TableCell></TableRow></TableHead>
          <Rows rows={PROPERTIES} />
        </Table>

        <Typography variant="h6">Field types</Typography>
        <Typography variant="body2" sx={{ mb: 1 }}>
          In the example: <code>caption</code> is a text box of up to 15 characters, <code>marker_url</code> an image, and{' '}
          <code>steps</code> a list where every item has a title and an image.
        </Typography>
        <Table size="small">
          <TableHead><TableRow><TableCell>Type</TableCell><TableCell>The form shows</TableCell><TableCell>What is saved</TableCell></TableRow></TableHead>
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
            <li>The app acts on the service <b>key</b>, not on the config. Two keys do something today, and each reads its fields by exactly these names: <code>custom_marker</code> (<code>marker_url</code>, <code>caption</code>, <code>usage_limit</code>) and <code>outsy_campaign</code> (<code>steps</code> with <code>step_title</code> and <code>step_image</code>).</li>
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
