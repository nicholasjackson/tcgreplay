// The menus' line icons, by the names lib/actions.js gives its items:
// Lucide icons, shadcn's set.
import X from '@lucide/svelte/icons/x';
import ChevronRight from '@lucide/svelte/icons/chevron-right';
import Crosshair from '@lucide/svelte/icons/crosshair';
import Eye from '@lucide/svelte/icons/eye';
import FileText from '@lucide/svelte/icons/file-text';
import ChevronLeft from '@lucide/svelte/icons/chevron-left';
import Hand from '@lucide/svelte/icons/hand';
import Armchair from '@lucide/svelte/icons/armchair';
import Paperclip from '@lucide/svelte/icons/paperclip';
import ArrowUpToLine from '@lucide/svelte/icons/arrow-up-to-line';
import ArrowDownToLine from '@lucide/svelte/icons/arrow-down-to-line';
import Trash2 from '@lucide/svelte/icons/trash-2';
import Orbit from '@lucide/svelte/icons/orbit';

export const ICONS = {
  close: X,
  chevron: ChevronRight,
  target: Crosshair,
  eye: Eye,
  text: FileText,
  back: ChevronLeft,
  // The pile views' six action cells.
  hand: Hand,
  bench: Armchair,
  attach: Paperclip,
  decktop: ArrowUpToLine,
  deckbottom: ArrowDownToLine,
  discard: Trash2,
  lost: Orbit,
};
